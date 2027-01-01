package maintenance

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

type Kind string

const (
	Fix      Kind = "fix"
	Optimize Kind = "optimize"
	Update   Kind = "update"
	Clean    Kind = "clean"
	Rollback Kind = "rollback"
	Install  Kind = "install"
	Settings Kind = "settings"
)

type Operation struct {
	Kind     Kind   `json:"action"`
	Target   string `json:"target"`
	Rights   string `json:"rights"`
	Risk     string `json:"risk"`
	Rollback string `json:"rollback,omitempty"`
	Preview  bool   `json:"preview"`
}

type Event struct {
	Time   time.Time `json:"time"`
	Kind   Kind      `json:"action"`
	Target string    `json:"target"`
	Status string    `json:"status"`
}

var filename = regexp.MustCompile(`^[0-9]{19}-[A-Z2-7]{26}\.json$`)

func eventFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.Type().IsRegular() && filename.MatchString(e.Name()) {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	slices.Reverse(files)
	return files, nil
}

func Journal(dir string) ([]Event, error) {
	files, err := eventFiles(dir)
	if err != nil {
		return nil, err
	}
	out := []Event{}
	for _, name := range files[:min(200, len(files))] {
		data, err := os.ReadFile(name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var e Event
		if err = json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func (e Event) write(path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".event-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = errors.Join(json.NewEncoder(f).Encode(e), f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Если процесс прервётся, запись started останется без ложного признака успеха.
func (p Plan) WithJournal(dir string) Plan {
	if p.Apply == nil {
		return p
	}
	run := p.Apply
	p.Apply = func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		e := Event{Time: time.Now().UTC(), Kind: p.Kind, Target: p.Target, Status: "started"}
		file := filepath.Join(dir, fmt.Sprintf("%019d-%s.json", e.Time.UnixNano(), rand.Text()))
		if err := e.write(file); err != nil {
			return err
		}
		err := run(ctx)
		e.Status = "done"
		if err != nil {
			e.Status = "failed"
		}
		if files, readErr := eventFiles(dir); readErr == nil && len(files) > 200 {
			for _, old := range files[200:] {
				_ = os.Remove(old)
			}
		}
		return errors.Join(err, e.write(file))
	}
	return p
}
