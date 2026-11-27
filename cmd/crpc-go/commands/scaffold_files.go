package commands

import (
	"bytes"
	"errors"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type scaffoldFile struct{ name, content string }
type scaffoldPlan struct {
	target string
	files  []scaffoldFile
}
type scaffoldArtifact struct {
	path     string
	info     os.FileInfo
	content  string
	complete bool
}

var scaffoldName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
var scaffoldProjectName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func validScaffoldName(name string) bool {
	return scaffoldName.MatchString(name) && token.IsIdentifier(sanitizePackageName(name))
}
func scaffoldConflict(p string) error {
	return fmt.Errorf("refusing to scaffold: target already exists or conflicts: %s; manually review, remove, or rename the existing target, then rerun the generator", p)
}

// os.Root keeps every operation inside the configured project even if an
// ancestor is renamed. Child symlinks are refused rather than followed.
func openScaffoldRoot(base string) (*os.Root, string, error) {
	abs, err := filepath.Abs(base)
	if err != nil {
		return nil, "", err
	}
	ancestor := abs
	prefix := ""
	for {
		info, err := os.Lstat(ancestor)
		if err == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, "", scaffoldConflict(ancestor)
			}
			root, e := os.OpenRoot(ancestor)
			return root, prefix, e
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, "", err
		}
		prefix = filepath.Join(filepath.Base(ancestor), prefix)
		ancestor = filepath.Dir(ancestor)
	}
}
func scaffoldParents(root *os.Root, dir string) error {
	if dir == "." {
		return nil
	}
	if err := scaffoldParents(root, filepath.Dir(dir)); err != nil {
		return err
	}
	s, err := root.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !s.IsDir() || s.Mode()&os.ModeSymlink != 0 {
		return scaffoldConflict(dir)
	}
	return nil
}
func scaffoldPreflight(root *os.Root, plans []scaffoldPlan) error {
	seen := []string{}
	for _, p := range plans {
		if !filepath.IsLocal(p.target) || p.target == "." {
			return fmt.Errorf("invalid scaffold destination %q", p.target)
		}
		if err := scaffoldParents(root, filepath.Dir(p.target)); err != nil {
			return err
		}
		if _, err := root.Lstat(p.target); err == nil {
			return scaffoldConflict(p.target)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		key := p.target
		if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		for _, other := range seen {
			if key == other || strings.HasPrefix(key, other+string(filepath.Separator)) || strings.HasPrefix(other, key+string(filepath.Separator)) {
				return scaffoldConflict(p.target)
			}
		}
		seen = append(seen, key)
		names := map[string]bool{}
		for _, f := range p.files {
			if !filepath.IsLocal(f.name) || f.name == "." || names[f.name] {
				return fmt.Errorf("invalid generated filename %q", f.name)
			}
			names[f.name] = true
		}
	}
	return nil
}
func writeScaffoldFiles(file *os.File, data []byte) error {
	n, err := file.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

// The injected writer is private and per invocation, making failure/rollback
// tests deterministic without shared mutable test hooks or a public API change.
func writeScaffoldPlans(base string, plans []scaffoldPlan, write func(*os.File, []byte) error) (err error) {
	plans = append([]scaffoldPlan(nil), plans...)
	root, prefix, err := openScaffoldRoot(base)
	if err != nil {
		return err
	}
	defer root.Close()
	for i := range plans {
		plans[i].target = filepath.Join(prefix, plans[i].target)
	}
	if err = scaffoldPreflight(root, plans); err != nil {
		return err
	}
	complete := false
	dirs := []scaffoldArtifact{}
	files := []scaffoldArtifact{}
	defer func() {
		if complete {
			return
		}
		for i := len(files) - 1; i >= 0; i-- {
			f := files[i]
			if scaffoldParents(root, filepath.Dir(f.path)) != nil {
				continue
			}
			s, e := root.Lstat(f.path)
			if e != nil || !s.Mode().IsRegular() || !os.SameFile(s, f.info) || s.Size() > int64(len(f.content)) {
				continue
			}
			actual, e := root.ReadFile(f.path)
			unchanged := bytes.HasPrefix([]byte(f.content), actual)
			if f.complete {
				unchanged = bytes.Equal([]byte(f.content), actual)
			}
			if e == nil && unchanged {
				_ = root.Remove(f.path)
			}
		}
		for i := len(dirs) - 1; i >= 0; i-- {
			d := dirs[i]
			if scaffoldParents(root, filepath.Dir(d.path)) != nil {
				continue
			}
			s, e := root.Lstat(d.path)
			if e == nil && s.IsDir() && os.SameFile(s, d.info) {
				_ = root.Remove(d.path)
			}
		}
	}()
	var mkdir func(string, bool) error
	mkdir = func(dir string, final bool) error {
		if dir == "." {
			return nil
		}
		if !final {
			s, e := root.Lstat(dir)
			if e == nil {
				if !s.IsDir() || s.Mode()&os.ModeSymlink != 0 {
					return scaffoldConflict(dir)
				}
				return nil
			}
			if !errors.Is(e, os.ErrNotExist) {
				return e
			}
			if e = mkdir(filepath.Dir(dir), false); e != nil {
				return e
			}
		}
		if e := root.Mkdir(dir, 0755); e != nil {
			if errors.Is(e, os.ErrExist) {
				if !final {
					s, se := root.Lstat(dir)
					if se == nil && s.IsDir() && s.Mode()&os.ModeSymlink == 0 {
						return nil
					}
				}
				return scaffoldConflict(dir)
			}
			return e
		}
		s, e := root.Lstat(dir)
		if e != nil {
			return e
		}
		dirs = append(dirs, scaffoldArtifact{path: dir, info: s})
		return nil
	}
	for _, p := range plans {
		if err = mkdir(filepath.Dir(p.target), false); err != nil {
			return err
		}
		if err = mkdir(p.target, true); err != nil {
			return err
		}
		owned := dirs[len(dirs)-1].info
		for _, f := range p.files {
			if err = scaffoldParents(root, p.target); err != nil {
				return err
			}
			s, e := root.Lstat(p.target)
			if e != nil {
				return e
			}
			if !os.SameFile(s, owned) {
				return scaffoldConflict(p.target)
			}
			dest := filepath.Join(p.target, f.name)
			if err = mkdir(filepath.Dir(dest), false); err != nil {
				return err
			}
			file, e := root.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0644)
			if e != nil {
				if errors.Is(e, os.ErrExist) {
					return scaffoldConflict(dest)
				}
				return e
			}
			info, e := file.Stat()
			if e != nil {
				file.Close()
				return e
			}
			files = append(files, scaffoldArtifact{path: dest, info: info, content: f.content})
			fileIndex := len(files) - 1
			e = func() (writeErr error) {
				defer func() {
					if closeErr := file.Close(); writeErr == nil {
						writeErr = closeErr
					}
				}()
				writeErr = write(file, []byte(f.content))
				files[fileIndex].complete = writeErr == nil
				return writeErr
			}()
			if e != nil {
				return e
			}
		}
	}
	complete = true
	return nil
}
