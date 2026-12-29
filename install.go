package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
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
	for _, t := range a.Run(ctx, "all").Recommendations {
		if arg != t.Binary && arg != t.Packages[a.System.Distro] {
			continue
		}
		if err := installTool(ctx, a, t); err != nil {
			return err
		}
		printReport(a.Run(ctx, "all"))
		return nil
	}
	return fmt.Errorf("программа %q не указана среди недостающих зависимостей", arg)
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
	candidate, err := a.Manager.Find(ctx, t)
	if err != nil {
		return err
	}
	source := "официальный репозиторий · pacman"
	if candidate.Manager == "yay" {
		source = "AUR · yay · проверьте сборочный сценарий перед установкой"
	}
	fmt.Printf("%s → %s (%s)\n", t.Binary, candidate.Package, source)
	if !confirm("Установить пакет " + candidate.Package + "?") {
		return fmt.Errorf("установка отменена")
	}
	return a.Manager.Install(ctx, candidate)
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
	files, err := repository.Fetch(ctx, url, a.Catalog)
	if err != nil {
		return err
	}
	for _, f := range files {
		fmt.Printf("  %s · %s · %s\n", f.ID, f.Version, f.Name)
	}
	fmt.Println("Каталог", a.Directory)
	if !confirm("Доверяете источнику и хотите установить эти модули?") {
		return fmt.Errorf("установка отменена")
	}
	if err := repository.Save(a.Directory, files); err != nil {
		return err
	}
	for _, f := range files {
		a.Entries = append(a.Entries, catalog.Entry{Module: f.Module, Source: url})
	}
	fmt.Printf("Установлено модулей — %d\n", len(files))
	return nil
}
