package background

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/history"
)

// Первая успешная выборка задаёт точку сравнения. Изменения числовых
// показателей без перехода между статусами не порождают уведомлений.
func (t Timer) Record(rows []history.Row) ([]string, error) {
	var previous map[string]string
	data, err := os.ReadFile(t.state())
	if err == nil {
		if err = json.Unmarshal(data, &previous); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	current := map[string]string{}
	var changes []string
	for _, row := range rows {
		current[row.ID] = row.Status
		if old, ok := previous[row.ID]; ok && old != row.Status {
			changes = append(changes, fmt.Sprintf("%s · %s → %s", row.ID, old, row.Status))
		}
	}
	slices.Sort(changes)
	if err = os.MkdirAll(filepath.Dir(t.state()), 0700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(filepath.Dir(t.state()), ".background-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(current)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	return changes, os.Rename(f.Name(), t.state())
}

func Notify(ctx context.Context, changes []string) error {
	if len(changes) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "notify-send", "--app-name=Doctor", "Doctor", strings.Join(changes[:min(10, len(changes))], "\n")).Run()
}
