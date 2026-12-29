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
	switch strings.ToLower(ask(prompt + " [да/Нет]")) {
	case "да", "д", "yes", "y":
		return true
	}
	return false
}

func install(ctx context.Context, a *app.App, arg string) error {
	if strings.Contains(arg, "://") {
		return installGit(ctx, a, arg)
	}
	p, err := dependencyPlan(ctx, a, arg)
	if err != nil {
		return err
	}
	if err = showPlan(ctx, p, false, false); err != nil {
		return err
	}
	printReport(a.Run(ctx, "all"))
	return nil
}

func recommend(ctx context.Context, a *app.App, r app.Report) error {
	if len(r.Recommendations) == 0 {
		return fmt.Errorf("дополнительных рекомендаций нет")
	}
	var items []ui.Option
	for _, t := range r.Recommendations {
		items = append(items, ui.Option{Text: t.Binary + " · " + t.Description})
	}
	picked, err := ui.Choose("Рекомендации", []string{"После выбора Doctor найдёт пакеты и запросит подтверждение."}, items, true)
	if err != nil {
		return err
	}
	for _, i := range picked {
		if err := installTool(ctx, a, r.Recommendations[i]); err != nil {
			return err
		}
	}
	return nil
}

func installTool(ctx context.Context, a *app.App, t p.Tool) error {
	p, err := toolPlan(ctx, a, t)
	if err != nil {
		return err
	}
	return showPlan(ctx, p, false, false)
}

func installGit(ctx context.Context, a *app.App, url string) error {
	if err := repository.Validate(url); err != nil {
		return err
	}
	if !a.Manager.Available("git") {
		fmt.Println("Для загрузки модулей требуется Git.")
		if err := installTool(ctx, a, p.Tool{Binary: "git"}); err != nil {
			return err
		}
	}
	p, err := gitPlan(ctx, a, url)
	if err != nil {
		return err
	}
	return showPlan(ctx, p, false, false)
}
