package history

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Entry struct {
	ID    int64  `json:"id"`
	Kind  string `json:"kind"`
	Time  string `json:"time"`
	Count int    `json:"count"`
}
type Average struct {
	Time   string  `json:"time"`
	ID     string  `json:"id"`
	Metric string  `json:"metric"`
	Mean   float64 `json:"mean"`
	Count  int     `json:"count"`
}
type Info struct {
	Policy  Policy `json:"policy"`
	Bytes   int64  `json:"bytes"`
	Reports int    `json:"reports"`
	Samples int    `json:"samples"`
	Manual  int    `json:"manual"`
	Hourly  int    `json:"hourly"`
	Warning string `json:"warning,omitempty"`
	Token   string `json:"-"`
}

func (s Store) Info(ctx context.Context) (Info, error) {
	size, err := s.size()
	info := Info{Policy: s.Policy.Defaults(), Bytes: size}
	if size == 0 || err != nil {
		return info, err
	}
	if size > int64(info.Policy.MiB)<<20 {
		info.Warning = ErrFull.Error()
	}
	var stats []struct {
		Reports, Samples, Manual, Hourly int
		Token                            string
	}
	err = s.sql(ctx, false, `SELECT
 (SELECT count(*) FROM records WHERE kind='report') reports,
 (SELECT count(*) FROM records WHERE kind='sample') samples,
 (SELECT count(*) FROM records WHERE kind='manual') manual,
 (SELECT count(*) FROM hourly) hourly, token FROM revision;`, &stats)
	if err != nil {
		return info, err
	}
	if len(stats) != 1 {
		return info, errors.New("неизвестный формат истории")
	}
	v := stats[0]
	info.Reports, info.Samples, info.Manual, info.Hourly, info.Token = v.Reports, v.Samples, v.Manual, v.Hourly, v.Token
	return info, nil
}
func (s Store) List(ctx context.Context, offset int) ([]Entry, error) {
	rows := []Entry{}
	size, err := s.size()
	if size == 0 || err != nil {
		return rows, err
	}
	err = s.sql(ctx, false, fmt.Sprintf("SELECT id,kind,datetime(ts,'unixepoch') time,json_array_length(data) count FROM records ORDER BY id DESC LIMIT 100 OFFSET %d;", offset), &rows)
	return rows, err
}
func (s Store) Averages(ctx context.Context, offset int) ([]Average, error) {
	rows := []Average{}
	size, err := s.size()
	if size == 0 || err != nil {
		return rows, err
	}
	err = s.sql(ctx, false, fmt.Sprintf("SELECT datetime(ts,'unixepoch') time,checkid id,metric,total/n mean,n count FROM hourly ORDER BY ts DESC,checkid,metric LIMIT 100 OFFSET %d;", offset), &rows)
	return rows, err
}
func (s Store) Read(ctx context.Context, id int64) ([]Row, error) {
	var result []struct{ Data string }
	if err := s.sql(ctx, false, fmt.Sprintf("SELECT data FROM records WHERE id=%d;", id), &result); err != nil {
		return nil, err
	}
	if len(result) != 1 {
		return nil, fmt.Errorf("снимок %d не найден", id)
	}
	var rows []Row
	err := json.Unmarshal([]byte(result[0].Data), &rows)
	return rows, err
}

// Без ID удаляются только автоматические записи. Список ID затрагивает
// только перечисленные ручные снимки. Смена ревизии отменяет удаление.
func (s Store) Preview(ctx context.Context, ids []string) (Info, func(context.Context) error, error) {
	info, err := s.Info(ctx)
	if err != nil {
		return info, nil, err
	}
	action := "DELETE FROM records WHERE kind!='manual'; DELETE FROM hourly;"
	if len(ids) > 0 {
		var nums []string
		for _, id := range ids {
			n, err := strconv.ParseInt(id, 10, 64)
			if err != nil || n <= 0 {
				return info, nil, errors.New("укажите ID ручных снимков")
			}
			nums = append(nums, strconv.FormatInt(n, 10))
		}
		where := " WHERE kind='manual' AND id IN (" + strings.Join(nums, ",") + ")"
		var counts []struct{ N int }
		if err = s.sql(ctx, false, "SELECT count(*) n FROM records"+where+";", &counts); err != nil {
			return info, nil, err
		}
		if len(counts) != 1 || counts[0].N != len(ids) {
			return info, nil, errors.New("проверьте ID ручных снимков")
		}
		action = "DELETE FROM records" + where + ";"
	} else if info.Reports+info.Samples+info.Hourly == 0 {
		return info, nil, nil
	}
	return info, func(ctx context.Context) error {
		sql := fmt.Sprintf(`BEGIN IMMEDIATE;
 CREATE TEMP TABLE guard(ok INTEGER NOT NULL CHECK(ok=1));
 INSERT INTO guard VALUES((SELECT token=CAST(X'%x' AS TEXT) FROM revision));
 %s
 UPDATE revision SET token=hex(randomblob(16));
 COMMIT;`, info.Token, action)
		if err := s.sql(ctx, true, sql, nil); err != nil {
			return fmt.Errorf("проверьте, не изменилась ли история, и повторите предпросмотр: %w", err)
		}
		return nil
	}, nil
}
