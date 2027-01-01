package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/repository"
	"github.com/Hecatoncheir/doctor/internal/ui"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func ask(prompt string) string {
	fmt.Print(prompt, " › ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimSpace(line)
}

func confirm(prompt string) bool {
	switch strings.ToLower(ask(prompt)) {
	case "да", "д", "yes", "y":
		return true
	}
	return false
}

func install(ctx context.Context, a *app.App, arg string) error {
	if strings.Contains(arg, "://") {
		return installGit(ctx, a, arg)
	}
	tool, err := dependency(a, arg)
	if err != nil {
		return err
	}
	if err = installTool(ctx, a, tool); err != nil {
		return err
	}
	printReport(a, a.RunForTool(ctx, tool.Binary))
	return nil
}

func chooseTools(a *app.App, r app.Report) ([]p.Tool, error) {
	if len(r.Recommendations) == 0 {
		return nil, fmt.Errorf("%s", a.Style.Text("dependency.none"))
	}
	var items []ui.Option
	for _, t := range r.Recommendations {
		items = append(items, ui.Option{Text: t.Binary + " · " + t.Description})
	}
	picked, err := ui.Choose(a.Style, a.Style.Text("recommendations"), []string{a.Style.Text("recommendations.help")}, items, true)
	if err != nil {
		return nil, err
	}
	var tools []p.Tool
	for _, i := range picked {
		tools = append(tools, r.Recommendations[i])
	}
	return tools, nil
}

func recommendationInstaller(a *app.App, r app.Report) ui.Installer {
	return func(ctx context.Context, id string, tools []p.Tool) ([]string, error) {
		if id == "" {
			picked, err := chooseTools(a, r)
			if err != nil {
				return nil, err
			}
			tools = picked
		}
		installed, err := installTools(ctx, a, tools)
		if len(installed) == 0 {
			return nil, err
		}
		if id != "" {
			return []string{id}, err
		}
		return affectedChecks(a, r, installed), err
	}
}

// В общем меню одна программа может быть нужна нескольким проверкам.
func affectedChecks(a *app.App, r app.Report, installed map[string]bool) []string {
	// Установка из общего меню не разрешает автоматический запуск тяжёлых проверок.
	allowed := map[string]bool{}
	for _, entry := range a.StartupEntries() {
		allowed[entry.ID] = true
	}
	var ids []string
	for _, item := range r.Results {
		if !allowed[item.ID] {
			continue
		}
		for _, tool := range item.Recommendations {
			if installed[tool.Binary] {
				ids = append(ids, item.ID)
				break
			}
		}
	}
	return ids
}

func installTools(ctx context.Context, a *app.App, tools []p.Tool) (map[string]bool, error) {
	installed := map[string]bool{}
	for _, tool := range tools {
		// Один пакет может предоставить сразу несколько отмеченных программ.
		if !a.Manager.Available(tool.Binary) {
			if err := installTool(ctx, a, tool); err != nil {
				return installed, err
			}
		}
		installed[tool.Binary] = true
	}
	return installed, nil
}

func installTool(ctx context.Context, a *app.App, t p.Tool) error {
	p, err := toolPlan(ctx, a, t)
	p = describe(a, request{Action: "install", Target: t.Binary}, p)
	if err != nil {
		return err
	}
	return showPlan(ctx, p, false, false, a.Style)
}

func installGit(ctx context.Context, a *app.App, url string) error {
	if err := repository.Validate(url); err != nil {
		return err
	}
	if !a.Manager.Available("git") {
		fmt.Println(a.Style.Text("git.required"))
		if err := installTool(ctx, a, p.Tool{Binary: "git"}); err != nil {
			return err
		}
	}
	p, err := prepare(ctx, a, request{Action: "install", Target: url})
	if err != nil {
		return err
	}
	return showPlan(ctx, p, false, false, a.Style)
}
