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
	"github.com/Hecatoncheir/doctor/internal/desktop"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	protocol "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type outcome struct {
	Status string           `json:"status"`
	Result *protocol.Result `json:"result,omitempty"`
}

type pending struct {
	activity *activity
	timer    *time.Timer
	result   *protocol.Result
	mu       sync.Mutex
	token    string
	expires  time.Time
	apply    func(context.Context) error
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

func (p *pending) issue(ctx context.Context, v plan) preview {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endPlan(pb.Event_REPLACED)
	p.result = v.Result
	p.token = ""
	p.apply = nil
	if v.Apply == nil {
		p.watchPlan(ctx, v)
		return preview{plan: v}
	}
	p.token = rand.Text()
	p.expires = time.Now().Add(5 * time.Minute)
	p.apply = v.Apply
	p.watchPlan(ctx, v)
	return preview{v, p.token, p.expires.UTC().Format(time.RFC3339)}
}

func (p *pending) execute(ctx context.Context, in approval) (outcome, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.apply == nil || p.token != in.Token || time.Now().After(p.expires) {
		return outcome{}, fmt.Errorf("план устарел или неизвестен. Запросите новый план")
	}
	p.linkPlan(ctx, in.Confirm)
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

type checkQuery struct {
	Target   string `json:"target,omitempty" jsonschema:"Категория, ID, @профиль, all или пустая строка для выбранного набора"`
	Duration int    `json:"duration_seconds,omitempty" jsonschema:"Для hardware.sensors наблюдать от 3 до 120 секунд. По умолчанию разовая проверка без наблюдения"`
}

func (q checkQuery) validate() error {
	if q.Duration != 0 && (q.Target != "hardware.sensors" || q.Duration < 3 || q.Duration > 120) {
		return fmt.Errorf("duration_seconds доступен для hardware.sensors в диапазоне от 3 до 120 секунд")
	}
	return nil
}

type symptomQuery struct {
	Symptom string `json:"symptom" jsonschema:"ID из doctor_list.scenarios"`
}
type codeQuery struct {
	Code string `json:"code" jsonschema:"ID или код результата из doctor_check"`
}

func newServer() *mcp.Server { return localServer(true) }
func localServer(changes bool) *mcp.Server {
	return serverWithState(changes, new(pending))
}

func serverWithState(changes bool, state *pending) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "doctor", Version: version}, nil)

	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_background", Description: "Показать состояние пользовательского таймера Doctor."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		a := baseApp()
		t := a.Style.Text
		status := background.New(a.Config).Status(ctx)
		if status["active"] {
			observeTarget(ctx, "active")
		} else {
			observeTarget(ctx, "inactive")
		}
		observeSummary(ctx, fmt.Sprintf("%s · %t     %s · %t     %s · %t", t("desktop.supported"), status["supported"], t("desktop.installed"), status["installed"], t("desktop.active"), status["active"]))
		return nil, status, nil
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_journal", Description: "Показать последние операции обслуживания без запуска команд."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		events, err := maintenance.Journal(journalDir(baseApp()))
		observeCount(ctx, len(events))
		for _, event := range events {
			observeSummary(ctx, event.Time.Local().Format("02.01 15:04")+"   "+label(string(event.Kind))+"   "+label(event.Target)+"   "+label(event.Status))
		}
		return nil, map[string]any{"events": events}, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_history", Description: "Показать историю, часовые средние, сравнить или экспортировать снимки без записи."}, func(ctx context.Context, _ *mcp.CallToolRequest, q historyQuery) (*mcp.CallToolResult, any, error) {
		a := baseApp()
		observeTarget(ctx, q.View)
		out, err := readHistory(ctx, a, q)
		observeCount(ctx, len(out.List)+len(out.Hourly)+len(out.Rows)+len(out.Diff))
		t := a.Style.Text
		observeSummary(ctx, fmt.Sprintf("%s · %d    %s · %d    %s · %d", t("desktop.reports"), out.Info.Reports, t("desktop.samples"), out.Info.Samples, t("desktop.snapshots"), out.Info.Manual))
		for _, v := range out.List {
			observeSummary(ctx, fmt.Sprintf("№%d    %s    %s · %d", v.ID, label(v.Kind), t("desktop.checkCount"), v.Count))
		}
		return nil, out, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_list", Description: "Показать версию Doctor, настройки, доступные модули и их зависимости."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			a, err := openApp(ctx)
			if err != nil {
				return nil, nil, err
			}
			defer a.Engine.Close(ctx)
			observeCount(ctx, len(a.Entries))
			observeCatalog(ctx, a)
			observeErrors(ctx, a.Errors)
			s := a.Settings
			s.Startup = s.StartupMode()
			return nil, map[string]any{"version": version, "variant": variant, "settings": s, "appearance": preferences(a), "profiles": a.Profiles(), "scenarios": a.Scenarios(), "modules": listRows(a), "errors": a.Errors}, nil
		})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_check", Description: "Запустить диагностику и получить рекомендации по установке программ."},
		func(ctx context.Context, _ *mcp.CallToolRequest, q checkQuery) (*mcp.CallToolResult, any, error) {
			if err := q.validate(); err != nil {
				return nil, nil, err
			}
			a, err := openApp(ctx)
			if err != nil {
				return nil, nil, err
			}
			defer a.Engine.Close(ctx)
			if !changes {
				a.Settings.History.Enabled = false
			}
			notify := progress(ctx, q.Target, a.Style.Text("desktop.checkError"))
			if q.Duration != 0 {
				result, err := a.ObserveTemperature(ctx, time.Duration(q.Duration)*time.Second, notify)
				if err != nil {
					return nil, nil, err
				}
				observeErrors(ctx, result.Errors)
				observeCount(ctx, result.Samples)
				return nil, result, nil
			}
			report := a.RunWithProgress(ctx, q.Target, notify)
			observeErrors(ctx, report.Errors)
			return nil, report, nil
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
		d, err := a.Diagnose(ctx, in.Symptom, progress(ctx, in.Symptom, a.Style.Text("desktop.checkError")))
		observeErrors(ctx, d.Errors)
		observeSummary(ctx, d.Scenario.Name)
		for _, h := range d.Hypotheses {
			observeSummary(ctx, h.Cause, h.Advice)
		}
		return nil, d, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_explain", Description: "Объяснить проверку или код результата без запуска диагностики."}, func(ctx context.Context, _ *mcp.CallToolRequest, in codeQuery) (*mcp.CallToolResult, any, error) {
		a, err := openApp(ctx)
		if err != nil {
			return nil, nil, err
		}
		defer a.Engine.Close(ctx)
		v, err := a.Explain(in.Code)
		if err == nil {
			observeTarget(ctx, v.ID)
			observeSummary(ctx, v.Code, v.Meaning, v.Advice)
			if a := observing(ctx); a != nil {
				a.event.Catalog = []*pb.Reading{{Id: v.ID, Name: v.Name, Status: "MANUAL"}}
			}
		}
		return nil, v, err
	})
	if !changes {
		return srv
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "doctor_plan", Description: "Проверить обновления или подготовить установку, настройку, обновление, откат, слияние .pacnew в локальном терминале либо очистку. Показать план перед doctor_apply. Следующий план заменяет предыдущий."},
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
			return nil, state.issue(ctx, v), nil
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
	publisher := desktop.NewPublisher()
	defer publisher.Close()
	state := new(pending)
	defer state.abandon()
	srv := serverWithState(true, state)
	srv.AddReceivingMiddleware(observe(publisher.Emit))
	return srv.Run(ctx, &mcp.StdioTransport{})
}
