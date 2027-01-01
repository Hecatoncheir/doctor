package pacnew

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const limit = 256 << 10

var (
	validName  = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_+@.-]*$`)
	backupName = regexp.MustCompile(`^(.+)\.doctor-[0-9]+\.bak$`)
	unsafeFile = errors.New("нужны обычные текстовые файлы без ссылок с защищёнными правами и владельцем каталога")
	changed    = errors.New("файл или права изменились, повторите просмотр")
)

type snapshot struct {
	stat unix.Stat_t
	data string
}
type Review struct {
	Path, Backup, Fingerprint string
	Hunks                     []Hunk
	rollback                  bool
	sourceName                string
	old, source               snapshot
	lines                     []string
}

func directory(root, rel string) (int, uint32, error) {
	fd, err := unix.Open(root, unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_RDONLY, 0)
	if err != nil {
		return -1, 0, err
	}
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&0022 != 0 || st.Uid != 0 && st.Uid != uint32(os.Geteuid()) {
		unix.Close(fd)
		return -1, 0, unsafeFile
	}
	owner := st.Uid
	for _, part := range strings.Split(rel, "/") {
		if part == "." {
			continue
		}
		next, err := unix.Openat(fd, part, unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_RDONLY, 0)
		unix.Close(fd)
		if err != nil {
			return -1, 0, err
		}
		fd = next
		if unix.Fstat(fd, &st) != nil || st.Uid != owner || st.Mode&0022 != 0 {
			unix.Close(fd)
			return -1, 0, unsafeFile
		}
	}
	return fd, owner, nil
}

func load(dir int, name string, owner uint32) (snapshot, error) {
	var s snapshot
	fd, err := unix.Openat(dir, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return s, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	st := &s.stat
	if unix.Fstat(fd, st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != owner || st.Nlink != 1 || st.Mode&07022 != 0 || st.Size > limit {
		return s, unsafeFile
	}
	if n, err := unix.Flistxattr(fd, nil); n > 0 || err != nil && !errors.Is(err, unix.ENOTSUP) {
		return s, unsafeFile
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) != st.Size || !utf8.Valid(data) || slices.Contains(data, 0) {
		return s, unsafeFile
	}
	s.data = string(data)
	return s, nil
}

func (s snapshot) id() string {
	st := s.stat
	return fmt.Sprintf("%d:%d:%d:%d:%d:%v:%x", st.Dev, st.Ino, st.Uid, st.Gid, st.Mode, st.Ctim, sha256.Sum256([]byte(s.data)))
}

func Open(root, mode, name string) (*Review, error) {
	if len(name) > 1024 || !filepath.IsLocal(name) || filepath.Clean(name) != name {
		return nil, unsafeFile
	}
	for _, part := range strings.Split(name, "/") {
		if !validName.MatchString(part) {
			return nil, unsafeFile
		}
	}
	path, source := name, name+".pacnew"
	switch mode {
	case "merge":
	case "rollback":
		m := backupName.FindStringSubmatch(name)
		if m == nil {
			return nil, errors.New("укажите резервную копию Doctor")
		}
		path, source = m[1], name
	default:
		return nil, errors.New("укажите merge или rollback")
	}
	if strings.HasSuffix(path, ".pacnew") || backupName.MatchString(path) {
		return nil, unsafeFile
	}
	dir, owner, err := directory(root, filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer unix.Close(dir)
	r := &Review{Path: path, sourceName: filepath.Base(source), rollback: mode == "rollback"}
	if r.old, err = load(dir, filepath.Base(path), owner); err != nil {
		return nil, err
	}
	if r.source, err = load(dir, filepath.Base(source), owner); err != nil {
		return nil, err
	}
	// Слияние не должно сделать закрытый шаблон доступнее, чем он был.
	if r.old.stat.Mode&^r.source.stat.Mode&0044 != 0 || r.old.stat.Mode&0040 != 0 && r.old.stat.Gid != r.source.stat.Gid {
		return nil, unsafeFile
	}
	r.Fingerprint = fmt.Sprintf("%x", sha256.Sum256([]byte(r.old.id()+"|"+r.source.id())))
	r.Backup = fmt.Sprintf("%s.doctor-%d.bak", path, uint64(r.old.stat.Ctim.Sec)*1e9+uint64(r.old.stat.Ctim.Nsec))
	r.lines = slices.Collect(strings.Lines(r.old.data))
	next := slices.Collect(strings.Lines(r.source.data))
	if path == "locale.gen" && !r.rollback {
		next = preserveLocales(r.lines, next)
	}
	r.Hunks, err = diff(r.lines, next)
	return r, err
}

func (r *Review) Select(ids []string) (map[int]bool, error) {
	if r.rollback && len(ids) > 0 {
		return nil, errors.New("откат применяется целиком")
	}
	return selection(ids, len(r.Hunks))
}

func (r *Review) Result(chosen map[int]bool) (string, error) {
	if r.rollback {
		return r.source.data, nil
	}
	text := combine(r.lines, r.Hunks, chosen)
	if text == r.old.data {
		return "", errors.New("изменений нет")
	}
	if len(text) > limit {
		return "", unsafeFile
	}
	if r.Path == "locale.gen" {
		lines := slices.Collect(strings.Lines(text))
		if !slices.Equal(lines, preserveLocales(r.lines, lines)) {
			return "", errors.New("выбор потеряет активную локаль, измените набор фрагментов")
		}
	}
	return text, nil
}

// Новые файлы создаются в том же каталоге, сначала с закрытыми правами.
func stage(dir int, data string, st unix.Stat_t) (string, error) {
	name := ".doctor-" + rand.Text()
	fd, err := unix.Openat(dir, name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, 0600)
	if err != nil {
		return "", err
	}
	f := os.NewFile(uintptr(fd), name)
	if _, err = f.WriteString(data); err == nil {
		err = f.Chown(int(st.Uid), int(st.Gid))
	}
	if err == nil {
		err = f.Chmod(os.FileMode(st.Mode & 0777))
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		unix.Unlinkat(dir, name, 0)
		return "", err
	}
	return name, nil
}

func (r *Review) Apply(ctx context.Context, root string, chosen map[int]bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	text, err := r.Result(chosen)
	if err != nil {
		return err
	}
	dir, owner, err := directory(root, filepath.Dir(r.Path))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	name := filepath.Base(r.Path)
	check := func() error {
		old, err := load(dir, name, owner)
		if err != nil || old.id() != r.old.id() {
			return changed
		}
		other, err := load(dir, r.sourceName, owner)
		if err != nil || other.id() != r.source.id() {
			return changed
		}
		return ctx.Err()
	}
	if err = check(); err != nil {
		return err
	}
	tmp, err := stage(dir, text, r.old.stat)
	if err != nil {
		return err
	}
	defer unix.Unlinkat(dir, tmp, 0)
	copyName, err := stage(dir, r.old.data, r.old.stat)
	if err != nil {
		return err
	}
	defer unix.Unlinkat(dir, copyName, 0)
	if err = unix.Renameat2(dir, copyName, dir, filepath.Base(r.Backup), unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	if err = unix.Fsync(dir); err != nil {
		return err
	}
	if err = check(); err != nil {
		return err
	}
	if err = unix.Renameat(dir, tmp, dir, name); err != nil {
		return err
	}
	return unix.Fsync(dir)
}
