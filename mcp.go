package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/Hecatoncheir/doctor/internal/background"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	protocol "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type outcome struct {
	Status string           `json:"status"`
	Result *protocol.Result `json:"result,omitempty"`
}

type pending struct {
	result  *protocol.Result
	mu      sync.Mutex
	token   string
	expires time.Time
	apply   func(context.Context) error
}

type preview struct {
	plan
	Token   string `json:"token,omitempty"`
	Expires string `json:"expires,omitempty"`
}

type approval struct {
	Token   string `json:"token" jsonschema:"Одноразовый идентификатор показанного плана"`
	Confirm bool   `json:"confirm" jsonschema:"true подтверждает исполнение, false отменяет план"`
}

func (p *pending) issue(v plan) preview {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.result = v.Result
	p.token = ""
	p.apply = nil
	if v.Apply == nil {
		return preview{plan: v}
	}
	p.token = rand.Text()
	p.expires = time.Now().Add(5 * time.Minute)
	p.apply = v.Apply
	return preview{v, p.token, p.expires.UTC().Format(time.RFC3339)}
}

func (p *pending) execute(ctx context.Context, in approval) (outcome, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.apply == nil || p.token != in.Token || time.Now().After(p.expires) {
		return outcome{}, fmt.Errorf("план устарел или неизвестен. Запросите новый план")
	}
	run, result := p.apply, p.result
	p.result = nil
	p.apply = nil
	p.token = ""
	if !in.Confirm {
		return outcome{Status: "отменено"}, nil
	}
	if err := run(ctx); err != nil {
		return outcome{}, err
	}
	return outcome{Status: "выполнено", Result: result}, nil
}

// Системные диалоги никогда не используют транспорт MCP для запроса пароля.
func terminalCommand(ctx context.Context, interactive bool, program string, args ...string) error {
	if !interactive {
		return exec.CommandContext(ctx, program, args...).Run()
	}
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		defer tty.Close()
		cmd := exec.CommandContext(ctx, program, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
		return cmd.Run()
	}
	for _, terminal := range []string{"kgx", "gnome-terminal"} {
		if _, err := exec.LookPath(terminal); err != nil {
			continue
		}
		return exec.CommandContext(ctx, terminal, append([]string{"--wait", "--", program}, args...)...).Run()
	}
	return fmt.Errorf("для диалога менеджера пакетов требуется терминал, kgx или gnome-terminal")
}

type query struct {
	Target string `json:"target,omitempty" jsonschema:"Категория, ID, @профиль, all или пустая строка для выбранного набора"`
}

type symptomQuery struct {
	Symptom string `json:"symptom" jsonschema:"ID из doctor_list.scenarios"`
}
type codeQuery struct {
	Code string `json:"code" jsonschema:"ID или код результата из doctor_check"`
}

func newServer() *mcp.Server { return localServer(true) }
func localServer(changes bool) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "doctor", Version: version}, nil)

	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_background", Description: "Показать состояние пользовательского таймера Doctor."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		return nil, background.New(baseApp().Config).Status(ctx), nil
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_journal", Description: "Показать последние операции обслуживания без запуска команд."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		events, err := maintenance.Journal(journalDir(baseApp()))
		return nil, map[string]any{"events": events}, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_history", Description: "Показать историю, часовые средние, сравнить или экспортировать снимки без записи."}, func(ctx context.Context, _ *mcp.CallToolRequest, q historyQuery) (*mcp.CallToolResult, any, error) {
		a := baseApp()
		out, err := readHistory(ctx, a, q)
		return nil, out, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_list", Description: "Показать версию Doctor, настройки, доступные модули и их зависимости."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			a, err := openApp(ctx)
			if err != nil {
				return nil, nil, err
			}
			defer a.Engine.Close(ctx)
			s := a.Settings
			s.Startup = s.StartupMode()
			return nil, map[string]any{"version": version, "variant": variant, "settings": s, "appearance": preferences(a), "profiles": a.Profiles(), "scenarios": a.Scenarios(), "modules": listRows(a), "errors": a.Errors}, nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_check", Description: "Запустить диагностику и получить рекомендации по установке программ."},
		func(ctx context.Context, _ *mcp.CallToolRequest, q query) (*mcp.CallToolResult, any, error) {
			a, err := openApp(ctx)
			if err != nil {
				return nil, nil, err
			}
			defer a.Engine.Close(ctx)
			if !changes {
				a.Settings.History.Enabled = false
			}
			return nil, a.Run(ctx, q.Target), nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_diagnose", Description: "Проверить симптом и связать гипотезы с кодами результатов из этого отчёта."}, func(ctx context.Context, _ *mcp.CallToolRequest, in symptomQuery) (*mcp.CallToolResult, any, error) {
		a, err := openApp(ctx)
		if err != nil {
			return nil, nil, err
		}
		defer a.Engine.Close(ctx)
		if !changes {
			a.Settings.History.Enabled = false
		}
		d, err := a.Diagnose(ctx, in.Symptom, nil)
		return nil, d, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_explain", Description: "Объяснить проверку или код результата без запуска диагностики."}, func(ctx context.Context, _ *mcp.CallToolRequest, in codeQuery) (*mcp.CallToolResult, any, error) {
		a, err := openApp(ctx)
		if err != nil {
			return nil, nil, err
		}
		defer a.Engine.Close(ctx)
		v, err := a.Explain(in.Code)
		return nil, v, err
	})
	if !changes {
		return srv
	}
	state := new(pending)
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_plan", Description: "Проверить обновления или подготовить установку, настройку, обновление, откат либо очистку. Показать план перед doctor_apply. Следующий план заменяет предыдущий."},
		func(ctx context.Context, _ *mcp.CallToolRequest, r request) (*mcp.CallToolResult, any, error) {
			a, err := openApp(ctx)
			if err != nil {
				return nil, nil, err
			}
			defer a.Engine.Close(ctx)
			a.Manager.Run = terminalCommand
			v, err := prepare(ctx, a, r)
			if err != nil {
				return nil, nil, err
			}
			return nil, state.issue(v), nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_apply", Description: "Подтвердить или отменить показанный план по одноразовому токену. Для паролей и системных подтверждений используется отдельный терминал."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in approval) (*mcp.CallToolResult, any, error) {
			status, err := state.execute(ctx, in)
			if err != nil {
				return nil, nil, err
			}
			return nil, status, nil
		})
	return srv
}

func serveMCP(ctx context.Context) error {
	restoreMCPSession(ctx)
	return newServer().Run(ctx, &mcp.StdioTransport{})
}
