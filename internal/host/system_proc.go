package host

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

var deletedLibrary = regexp.MustCompile(`(?m)^[0-9a-f]+-[0-9a-f]+ [r-][w-]x[ps] [^\n]*[.]so([.][0-9]+)* \(deleted\)$`)

func processFlags(ctx context.Context, root string, libraries bool) (facts.ProcessState, error) {
	var out facts.ProcessState
	entries, err := os.ReadDir(root)
	if err != nil {
		return out, err
	}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		if err = ctx.Err(); err != nil {
			return out, err
		}
		flagged, err := processFlag(root+"/"+entry.Name(), libraries)
		if err != nil {
			if !os.IsNotExist(err) {
				out.Skipped++
			}
			continue
		}
		out.Checked++
		if flagged {
			out.Count++
			if len(out.PIDs) < 25 {
				out.PIDs = append(out.PIDs, pid)
			}
		}
	}
	if out.Checked == 0 {
		return out, fmt.Errorf("нет доступа к процессам")
	}
	return out, nil
}

func processFlag(dir string, libraries bool) (bool, error) {
	if libraries {
		file, err := os.Open(dir + "/maps")
		if err != nil {
			return false, err
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Bytes()
			if bytes.HasSuffix(line, []byte(" (deleted)")) && deletedLibrary.Match(line) {
				return true, nil
			}
		}
		return false, scanner.Err()
	}
	raw, err := os.ReadFile(dir + "/stat")
	if err != nil {
		return false, err
	}
	i := strings.LastIndexByte(string(raw), ')')
	if i < 1 || len(raw) <= i+2 {
		return false, fmt.Errorf("неверный stat")
	}
	return raw[i+2] == 'Z', nil
}

func resourceLimits(root string) (facts.Limits, error) {
	var v facts.Limits
	fields := func(name string) []string {
		data, _ := os.ReadFile(root + "/" + name)
		return strings.Fields(string(data))
	}
	files, threads, load := fields("sys/fs/file-nr"), fields("sys/kernel/threads-max"), fields("loadavg")
	if len(files) != 3 || len(threads) != 1 || len(load) < 4 {
		return v, fmt.Errorf("нет данных о лимитах")
	}
	_, total, _ := strings.Cut(load[3], "/")
	var unused uint64
	for _, field := range []struct {
		dst   *uint64
		value string
	}{
		{&v.Files.Used, files[0]}, {&unused, files[1]}, {&v.Files.Max, files[2]}, {&v.Threads.Used, total}, {&v.Threads.Max, threads[0]},
	} {
		n, err := strconv.ParseUint(field.value, 10, 64)
		if err != nil {
			return v, fmt.Errorf("неверное значение лимита")
		}
		*field.dst = n
	}
	if unused > v.Files.Used || v.Files.Max == 0 || v.Threads.Max == 0 {
		return v, fmt.Errorf("неверные границы лимита")
	}
	v.Files.Used -= unused
	return v, nil
}
