package maintenance

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Внешний менеджер пакетов может завершиться успешно и после отказа в его
// собственном диалоге. Проверяем оставшихся кандидатов отдельным запросом.
func (s System) Checked(p Plan, scope string, upgrade bool) Plan {
	if p.Apply == nil {
		return p
	}
	run := p.Apply
	refresh := func(ctx context.Context) (Plan, error) {
		if upgrade {
			return s.Upgrade(ctx, scope)
		}
		return s.Clean(ctx, scope, nil)
	}
	p.Apply = func(ctx context.Context) error {
		if upgrade {
			now, err := refresh(ctx)
			if err != nil {
				return err
			}
			if !slices.Equal(now.Command, p.Command) || !slices.Equal(now.Details, p.Details) {
				return errors.New("план обновления изменился, повторите просмотр")
			}
		}
		if err := run(ctx); err != nil {
			return err
		}
		if scope == "orphans" {
			installed, err := s.Read(ctx, "pacman", "-Qq")
			if err != nil {
				return err
			}
			packages := strings.Fields(installed)
			for _, name := range p.Details {
				if slices.Contains(packages, name) {
					return fmt.Errorf("пакет %s остался в системе", name)
				}
			}
			return nil
		}
		after, err := refresh(ctx)
		if err != nil {
			return fmt.Errorf("не удалось проверить результат: %w", err)
		}
		if after.Apply == nil || scope == "managers" && s.Distro == "darwin" {
			return nil
		}
		for _, item := range p.Details {
			if strings.TrimSpace(item) != "" && slices.Contains(after.Details, item) {
				return errors.New("часть изменений не подтверждена, повторите просмотр")
			}
		}
		return nil
	}
	return p
}
