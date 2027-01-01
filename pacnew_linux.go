package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/pacnew"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"golang.org/x/term"
)

func pacnewPlan(a *app.App, r request) (plan, error) {
	if len(r.Names) == 0 || a.Manager.Distro != "arch" {
		return plan{}, errors.New("для Arch Linux укажите файл относительно /etc")
	}
	review, err := pacnew.Open("/etc", r.Target, r.Names[0])
	if err != nil {
		return plan{}, err
	}
	return reviewPlan(a, r, review)
}

func reviewPlan(a *app.App, r request, review *pacnew.Review) (plan, error) {
	t := a.Style.Text
	chosen, err := review.Select(r.Names[1:])
	if err != nil {
		return plan{}, err
	}
	p := plan{Title: t("pacnew."+r.Target) + " · /etc/" + review.Path}
	if review.Path == "locale.gen" && r.Target == "merge" {
		p.Details = append(p.Details, t("pacnew.locales"))
	}
	if len(review.Hunks) == 0 {
		p.Details = append(p.Details, t("pacnew.same"))
		return p, nil
	}
	if len(chosen) > 0 {
		if _, err = review.Result(chosen); err != nil {
			return plan{}, err
		}
	}
	for i, h := range review.Hunks {
		line := hunkLabel(i, h)
		if chosen[i+1] {
			line = "✓ " + line
		}
		p.Details = append(p.Details, line)
	}
	p.Details = append(p.Details, t("pacnew.terminal"), t("pacnew.backup")+" · /etc/"+review.Backup)
	p.Rollback = "doctor pacnew rollback " + review.Backup
	exe, err := os.Executable()
	if err != nil {
		return plan{}, err
	}
	// Содержимое файлов не попадает в аргументы, план или транспорт MCP.
	args := []string{"--", exe, "__pacnew", a.Style.WithDefaults().Language.ID, r.Target, review.Fingerprint}
	args = append(args, r.Names...)
	p.Apply = func(ctx context.Context) error { return a.Manager.Run(ctx, true, "/usr/bin/sudo", args...) }
	return p, nil
}

func hunkLabel(i int, h pacnew.Hunk) string {
	return fmt.Sprintf("#%d · L%d · −%d +%d", i+1, h.Start+1, len(h.Old), len(h.New))
}

func printHunk(i int, h pacnew.Hunk) {
	fmt.Println(hunkLabel(i, h))
	for _, line := range h.Old {
		fmt.Println("−", strconv.Quote(line))
	}
	for _, line := range h.New {
		fmt.Println("+", strconv.Quote(line))
	}
}

func pacnewDiff(args []string, asJSON bool) error {
	if asJSON || len(args) != 1 || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("локальный просмотр в терминале · doctor pacnew diff locale.gen")
	}
	review, err := pacnew.Open("/etc", "merge", args[0])
	if err != nil {
		return err
	}
	for i, h := range review.Hunks {
		printHunk(i, h)
	}
	if len(review.Hunks) == 0 {
		fmt.Println(baseApp().Style.Text("pacnew.same"))
	}
	return nil
}

// Привилегированный процесс использует только встроенный словарь и фиксированный /etc.
func pacnewHelper(ctx context.Context, args []string) error {
	if len(args) < 4 || os.Geteuid() != 0 || !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("нужен локальный терминал и подтверждение sudo")
	}
	lang, mode, fingerprint, name := args[0], args[1], args[2], args[3]
	review, err := pacnew.Open("/etc", mode, name)
	if err != nil {
		return err
	}
	if fingerprint != review.Fingerprint {
		return errors.New("план устарел, повторите просмотр")
	}
	t := presentation.Builtin(lang).Text
	fmt.Println(t("pacnew."+mode), "· /etc/"+review.Path)
	chosen, err := chooseHunks(review, mode, args[4:], printHunk, func() string { return ask(t("pacnew.choose")) })
	if err != nil {
		return err
	}
	fmt.Println(t("pacnew.backup"), "· /etc/"+review.Backup)
	if !confirm(t("pacnew.write") + " " + t("yesno")) {
		return errors.New(t("cancel"))
	}
	return review.Apply(ctx, "/etc", chosen)
}

func pacnewMenu(a *app.App, r request) (request, error) {
	name := ask(a.Style.Text("pacnew.file"))
	if name == "" {
		return request{}, errors.New(a.Style.Text("cancel"))
	}
	r.Names = []string{name}
	return r, nil
}

func chooseHunks(review *pacnew.Review, mode string, ids []string, show func(int, pacnew.Hunk), answer func() string) (map[int]bool, error) {
	chosen, err := review.Select(ids)
	if err != nil {
		return nil, err
	}
	interactive := len(ids) == 0 && mode == "merge"
	for i, h := range review.Hunks {
		if !interactive && mode == "merge" && !chosen[i+1] {
			continue
		}
		show(i, h)
		if !interactive {
			continue
		}
		switch strings.ToLower(answer()) {
		case "y", "yes", "д", "да":
			chosen[i+1] = true
		case "n", "no", "н", "нет":
			continue
		default:
			return nil, context.Canceled
		}
	}
	_, err = review.Result(chosen)
	return chosen, err
}
