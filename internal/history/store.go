// Package history хранит только статусы проверок и числовые показатели.
package history

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Policy struct {
	Enabled bool `json:"enabled"`
	Hours   int  `json:"sampleHours"`
	Days    int  `json:"hourlyDays"`
	Reports int  `json:"reportDays"`
	MiB     int  `json:"maxMiB"`
}

func (p Policy) Defaults() Policy {
	for ptr, def := range map[*int]int{&p.Hours: 24, &p.Days: 30, &p.Reports: 90, &p.MiB: 128} {
		if *ptr == 0 {
			*ptr = def
		}
	}
	return p
}

func (p Policy) Change(args []string) (Policy, error) {
	p = p.Defaults()
	if len(args) != 1 && len(args) != 5 || args[0] != "on" && args[0] != "off" {
		return p, errors.New("укажите on или off и при необходимости четыре числа (часы, дни средних, дни отчётов, МиБ)")
	}
	p.Enabled = args[0] == "on"
	if len(args) == 5 {
		for i, ptr := range []*int{&p.Hours, &p.Days, &p.Reports, &p.MiB} {
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 || n > 100000 {
				return p, errors.New("значения должны быть от 1 до 100000")
			}
			*ptr = n
		}
	}
	return p, nil
}

type Store struct {
	File   string
	Policy Policy
}

type Row struct {
	ID      string             `json:"id"`
	Status  string             `json:"status"`
	Metrics map[string]float64 `json:"metrics,omitempty"`
}

const (
	Report = "report"
	Sample = "sample"
	Manual = "manual"
)

const schema = `
PRAGMA auto_vacuum=FULL;
BEGIN IMMEDIATE;
CREATE TABLE IF NOT EXISTS revision(token TEXT);
DELETE FROM revision; INSERT INTO revision VALUES(hex(randomblob(16)));
CREATE TABLE IF NOT EXISTS records(id INTEGER PRIMARY KEY AUTOINCREMENT, ts INTEGER, kind TEXT, data TEXT);
CREATE INDEX IF NOT EXISTS expiry ON records(kind,ts);
CREATE TABLE IF NOT EXISTS hourly(ts INTEGER, checkid TEXT, metric TEXT, total REAL, n INTEGER, PRIMARY KEY(ts,checkid,metric)) WITHOUT ROWID;
`

func (s Store) size() (int64, error) {
	info, err := os.Lstat(s.File)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, errors.New("история должна быть обычным файлом")
	}
	return info.Size(), nil
}

func Available() error {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		return errors.New("требуется SQLite · doctor install sqlite3")
	}
	return nil
}

// Текстовые данные поступают только в виде шестнадцатеричных литералов.
// Запрещены команды оболочки SQLite и загрузка пользовательского .sqliterc.
func (s Store) sql(ctx context.Context, write bool, query string, dest any) error {
	if err := Available(); err != nil {
		return err
	}
	if _, err := s.size(); err != nil {
		return err
	}
	args := []string{"-safe", "-batch", "-bail", "-init", os.DevNull, "-json", "-cmd", ".timeout 2000"}
	if !write {
		args = append(args, "-readonly")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sqlite3", append(args, s.File)...)
	cmd.Stdin = strings.NewReader("PRAGMA trusted_schema=OFF;\n" + query + "\n")
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if fail, ok := err.(*exec.ExitError); ok {
		return fmt.Errorf("SQLite · %s", strings.TrimSpace(string(fail.Stderr)))
	}
	if err != nil {
		return err
	}
	if dest != nil && len(out) > 0 {
		return json.Unmarshal(out, dest)
	}
	return nil
}

func (s Store) Save(ctx context.Context, at time.Time, kind string, rows []Row) error {
	if kind != Report && kind != Manual && kind != Sample {
		return errors.New("неизвестный тип снимка")
	}
	if len(rows) == 0 {
		return errors.New("нет результатов для записи")
	}
	p := s.Policy.Defaults()
	if min(p.Hours, p.Days, p.Reports, p.MiB) < 1 || max(p.Hours, p.Days, p.Reports, p.MiB) > 100000 {
		return errors.New("проверьте параметры хранения истории")
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if err = Available(); err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.File), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.File, os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		f.Close()
	} else if !os.IsExist(err) {
		return err
	}
	q := fmt.Sprintf("%s INSERT INTO records(ts,kind,data) VALUES(%d,'%s',CAST(X'%s' AS TEXT));", schema, at.Unix(), kind, hex.EncodeToString(data))
	if kind == Sample {
		q += `
INSERT INTO hourly
 SELECT ts/3600*3600,json_extract(r.value,'$.id'),m.key,m.value,1
 FROM records,json_each(data) r,json_each(r.value,'$.metrics') m
 WHERE records.id=last_insert_rowid()
 ON CONFLICT DO UPDATE SET total=total+excluded.total,n=n+1;`
	}
	q += fmt.Sprintf(`
 DELETE FROM records WHERE kind='sample' AND ts<=%d;
 DELETE FROM records WHERE kind='report' AND ts<=%d;
 DELETE FROM hourly WHERE ts+3600<=%d;
 COMMIT;`, at.Unix()-int64(p.Hours)*3600, at.Unix()-int64(p.Reports)*86400, at.Unix()-int64(p.Days)*86400)
	if err = s.sql(ctx, true, q, nil); err != nil {
		return err
	}
	return s.trim(ctx, int64(p.MiB)<<20)
}

var ErrFull = errors.New("превышен лимит истории, ручные снимки сохранены. Увеличьте лимит или удалите ненужные снимки")

// Удаляем по времени, включая часовые сводки. Число страниц проверяем
// после фиксации транзакции, когда SQLite уже освободил пустые страницы.
func (s Store) trim(ctx context.Context, limit int64) error {
	for {
		size, err := s.size()
		if err != nil || size <= limit {
			return err
		}
		var removed []struct{ N int }
		err = s.sql(ctx, true, fmt.Sprintf(`
BEGIN IMMEDIATE;
CREATE TEMP TABLE stale AS
 WITH candidates AS (
 SELECT ts,id,length(data) AS bytes FROM records WHERE kind!='manual'
 UNION ALL SELECT ts,0,sum(32+length(checkid)+length(metric)) FROM hourly GROUP BY ts
 ), ranked AS (
 SELECT ts,id,sum(bytes) OVER (ORDER BY ts,id)-bytes AS prior FROM candidates
 )
 SELECT * FROM ranked WHERE prior<%d;
 UPDATE revision SET token=hex(randomblob(16));
 DELETE FROM records WHERE kind!='manual' AND id IN (SELECT id FROM stale);
 DELETE FROM hourly WHERE ts IN (SELECT ts FROM stale WHERE id=0);
 SELECT count(*) AS n FROM stale;
COMMIT;`, size-limit), &removed)
		if err != nil {
			return err
		}
		if len(removed) != 1 || removed[0].N == 0 {
			return ErrFull
		}
	}
}
