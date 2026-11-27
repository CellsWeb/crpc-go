package commands

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func scaffoldSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		value := info.Mode().String()
		if info.Mode()&os.ModeSymlink != 0 {
			link, e := os.Readlink(p)
			if e != nil {
				return e
			}
			value += link
		} else if !d.IsDir() {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			value += fmt.Sprintf("%x", sha256.Sum256(b))
		}
		out[rel] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func TestScaffoldSafetyExisting(t *testing.T) {
	for _, kind := range []string{"function", "middleware"} {
		for _, existing := range []string{"empty", "customized", "file", "symlink", "dangling"} {
			t.Run(kind+"/"+existing, func(t *testing.T) {
				root := t.TempDir()
				target := filepath.Join(root, "middlewares", "sample")
				if kind == "function" {
					target = filepath.Join(root, "functions", "catalog", "sample")
				}
				if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
					t.Fatal(err)
				}
				switch existing {
				case "file":
					os.WriteFile(target, []byte("developer"), 0644)
				case "symlink", "dangling":
					other := t.TempDir()
					os.WriteFile(filepath.Join(other, "business.go"), []byte("keep"), 0644)
					if existing == "dangling" {
						other = filepath.Join(other, "absent")
					}
					if err := os.Symlink(other, target); err != nil {
						t.Fatal(err)
					}
				default:
					os.Mkdir(target, 0755)
					if existing == "customized" {
						for _, n := range []string{"contracts.go", "constants.go", "middlewares.go", "run.go"} {
							os.WriteFile(filepath.Join(target, n), []byte("custom "+n), 0644)
						}
					}
				}
				before := scaffoldSnapshot(t, root)
				var err error
				if kind == "function" {
					err = ScaffoldFunction(root, "catalog", "sample", false, []string{"tenant"})
				} else {
					err = ScaffoldMiddleware(root, "sample", "test")
				}
				if err == nil {
					t.Error("existing target accepted")
				}
				if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
					t.Error("existing developer tree changed")
				}
			})
		}
	}
}
func TestScaffoldSafetyInvalidNames(t *testing.T) {
	for _, name := range []string{"../escape", "a/b", "a\\b", "..", "/absolute", "bad\x00name"} {
		t.Run(fmt.Sprintf("%q", name), func(t *testing.T) {
			root := t.TempDir()
			before := scaffoldSnapshot(t, root)
			if ScaffoldFunction(root, "catalog", name, false, nil) == nil {
				t.Error("unsafe function name accepted")
			}
			if ScaffoldFunction(root, name, "sample", false, nil) == nil {
				t.Error("unsafe namespace accepted")
			}
			if ScaffoldMiddleware(root, name, "") == nil {
				t.Error("unsafe middleware accepted")
			}
			if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
				t.Error("invalid input modified tree")
			}
		})
	}
}
func TestScaffoldSafetyParentSymlink(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	os.Mkdir(filepath.Join(root, "functions"), 0755)
	os.Symlink(other, filepath.Join(root, "functions", "catalog"))
	before, external := scaffoldSnapshot(t, root), scaffoldSnapshot(t, other)
	if ScaffoldFunction(root, "catalog", "sample", false, nil) == nil {
		t.Error("symlink parent accepted")
	}
	if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) || !reflect.DeepEqual(external, scaffoldSnapshot(t, other)) {
		t.Error("symlink target modified")
	}
}
func TestScaffoldSafetyBatchPreflight(t *testing.T) {
	for _, bad := range []string{"duplicate", "existing", "invalid"} {
		for _, file := range []bool{false, true} {
			t.Run(fmt.Sprint(bad, file), func(t *testing.T) {
				root := t.TempDir()
				target := filepath.Join(root, "functions/catalog/taken")
				os.MkdirAll(target, 0755)
				os.WriteFile(filepath.Join(target, "run.go"), []byte("custom"), 0644)
				second := "fresh"
				if bad == "existing" {
					second = "taken"
				}
				if bad == "invalid" {
					second = "../escape"
				}
				specs := []FunctionSpec{{Namespace: "catalog", FunctionName: "fresh"}, {Namespace: "catalog", FunctionName: second}}
				input := filepath.Join(root, "batch.json")
				if file {
					os.WriteFile(input, []byte(fmt.Sprintf(`[{"namespace":"catalog","functionName":"fresh"},{"namespace":"catalog","functionName":%q}]`, second)), 0644)
				}
				before := scaffoldSnapshot(t, root)
				var err error
				if file {
					err = ScaffoldBatchFromFile(root, input)
				} else {
					err = ScaffoldBatch(root, specs)
				}
				if err == nil {
					t.Error("invalid batch accepted")
				}
				if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
					t.Error("batch partially modified developer tree")
				}
			})
		}
	}
}
func TestScaffoldSafetyConcurrent(t *testing.T) {
	for _, kind := range []string{"function", "middleware"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(filepath.Join(root, "sentinel"), []byte("keep"), 0644)
			var wg sync.WaitGroup
			results := make(chan error, 8)
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if kind == "function" {
						results <- ScaffoldFunction(root, "catalog", "sample", false, nil)
					} else {
						results <- ScaffoldMiddleware(root, "sample", "")
					}
				}()
			}
			wg.Wait()
			close(results)
			wins := 0
			for err := range results {
				if err == nil {
					wins++
				}
			}
			if wins != 1 {
				t.Fatalf("got %d winners", wins)
			}
			data, _ := os.ReadFile(filepath.Join(root, "sentinel"))
			if string(data) != "keep" {
				t.Fatal("sentinel modified")
			}
		})
	}
}
func TestScaffoldSafetyExistingNamespace(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "functions/catalog"), 0755)
	if err := ScaffoldFunction(root, "catalog", "sample", false, []string{"tenant"}); err != nil {
		t.Fatal(err)
	}
	before := scaffoldSnapshot(t, root)
	if err := ScaffoldFunction(root, "catalog", "sample", false, nil); err == nil || !strings.Contains(strings.ToLower(err.Error()), "exist") {
		t.Fatal("duplicate not refused", err)
	}
	if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
		t.Fatal("duplicate modified tree")
	}
}

func TestScaffoldSafetyRollback(t *testing.T) {
	for _, mode := range []string{"write", "panic", "collision", "edit", "batch"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(filepath.Join(root, "sentinel"), []byte("keep"), 0644)
			before := scaffoldSnapshot(t, root)
			plan, err := planFunction("catalog", "sample", false, nil)
			if err != nil {
				t.Fatal(err)
			}
			plans := []scaffoldPlan{plan}
			if mode == "batch" {
				p, _ := planFunction("catalog", "second", false, nil)
				plans = append(plans, p)
			}
			calls := 0
			writer := func(file *os.File, data []byte) error {
				calls++
				if mode == "collision" && calls == 1 {
					if err := os.WriteFile(filepath.Join(root, plan.target, "middlewares.go"), []byte("injected business code"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				if mode == "edit" && calls == 2 {
					os.WriteFile(filepath.Join(root, plan.target, "contracts.go"), []byte("developer changed it"), 0644)
					return errors.New("injected error")
				}
				if (mode == "write" || mode == "panic") && calls == 2 {
					file.Write(data[:5])
					if mode == "panic" {
						panic("injected panic")
					}
					return errors.New("injected partial write")
				}
				if mode == "batch" && calls == 4 {
					return errors.New("batch disk failure")
				}
				return writeScaffoldFiles(file, data)
			}
			func() {
				if mode == "panic" {
					defer func() {
						if recover() == nil {
							t.Error("expected injected panic")
						}
					}()
				}
				if writeScaffoldPlans(root, plans, writer) == nil {
					t.Error("injected failure accepted")
				}
			}()
			if mode == "collision" {
				b, _ := os.ReadFile(filepath.Join(root, plan.target, "middlewares.go"))
				if string(b) != "injected business code" {
					t.Fatal("injected developer file lost")
				}
			} else if mode == "edit" {
				b, _ := os.ReadFile(filepath.Join(root, plan.target, "contracts.go"))
				if string(b) != "developer changed it" {
					t.Fatal("developer edit lost")
				}
			} else if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
				t.Fatal("own artifact cleanup failed")
			}
		})
	}
}
func TestScaffoldSafetyCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "crpc-go")
	build := exec.Command("go", "build", "-o", binary, "..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v %s", err, out)
	}
	for _, kind := range []string{"function", "middleware"} {
		for _, existing := range []string{"empty", "customized", "file", "symlink", "dangling"} {
			t.Run(kind+"/"+existing, func(t *testing.T) {
				root, external := t.TempDir(), t.TempDir()
				target := filepath.Join(root, "middlewares", "sample")
				if kind == "function" {
					target = filepath.Join(root, "functions/catalog/sample")
				}
				os.MkdirAll(filepath.Dir(target), 0755)
				if existing == "file" {
					os.WriteFile(target, []byte("developer"), 0644)
				} else if existing == "symlink" || existing == "dangling" {
					os.WriteFile(filepath.Join(external, "run.go"), []byte("external code"), 0644)
					to := external
					if existing == "dangling" {
						to = filepath.Join(to, "missing")
					}
					os.Symlink(to, target)
				} else {
					os.Mkdir(target, 0755)
					if existing == "customized" {
						for _, f := range []string{"contracts.go", "constants.go", "middlewares.go", "run.go"} {
							os.WriteFile(filepath.Join(target, f), []byte("custom "+f), 0644)
						}
					}
				}
				before, other := scaffoldSnapshot(t, root), scaffoldSnapshot(t, external)
				args := []string{"create:" + kind, "--name", "sample"}
				if kind == "function" {
					args = append(args, "--ns", "catalog")
				}
				c := exec.Command(binary, args...)
				c.Dir = root
				if out, err := c.CombinedOutput(); err == nil {
					t.Fatalf("existing target CLI returned success: %s", out)
				}
				if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) || !reflect.DeepEqual(other, scaffoldSnapshot(t, external)) {
					t.Fatal("CLI refusal changed developer files")
				}
			})
		}
	}
	for _, mode := range []string{"--batch", "--file"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			data := `[{"namespace":"catalog","functionName":"fresh"},{"namespace":"catalog","functionName":"fresh"}]`
			arg := data
			if mode == "--file" {
				arg = filepath.Join(root, "spec.json")
				os.WriteFile(arg, []byte(data), 0644)
			}
			before := scaffoldSnapshot(t, root)
			c := exec.Command(binary, "create:function", mode, arg)
			c.Dir = root
			if out, err := c.CombinedOutput(); err == nil {
				t.Fatalf("duplicate CLI batch succeeded: %s", out)
			}
			if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
				t.Fatal("CLI batch made partial writes")
			}
		})
	}
}

func TestScaffoldSafetyProjectExisting(t *testing.T) {
	for _, collision := range []string{"empty", "customized", "file", "symlink", "dangling"} {
		t.Run(collision, func(t *testing.T) {
			root, other := t.TempDir(), t.TempDir()
			target := filepath.Join(root, "my-api")
			os.WriteFile(filepath.Join(other, "go.mod"), []byte("external code"), 0644)
			switch collision {
			case "file":
				os.WriteFile(target, []byte("developer file"), 0644)
			case "symlink":
				os.Symlink(other, target)
			case "dangling":
				os.Symlink(filepath.Join(other, "missing"), target)
			default:
				os.Mkdir(target, 0755)
				if collision == "customized" {
					os.WriteFile(filepath.Join(target, "go.mod"), []byte("custom module"), 0644)
				}
			}
			before, external := scaffoldSnapshot(t, root), scaffoldSnapshot(t, other)
			if InitProject(target) == nil {
				t.Error("existing project accepted")
			}
			if !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) || !reflect.DeepEqual(external, scaffoldSnapshot(t, other)) {
				t.Error("project initializer modified existing developer tree")
			}
		})
	}
}

func TestScaffoldSafetyMiddlewareAndNestedRollback(t *testing.T) {
	for _, kind := range []string{"middleware", "project"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			before := scaffoldSnapshot(t, root)
			plan, _ := planMiddleware("sample", "")
			if kind == "project" {
				plan = scaffoldPlan{target: "my-api", files: []scaffoldFile{{"go.mod", "module my-api"}, {filepath.Join("cmd", "server", "main.go"), "package main"}}}
			}
			n := 0
			err := writeScaffoldPlans(root, []scaffoldPlan{plan}, func(f *os.File, b []byte) error {
				n++
				if n == 2 {
					f.Write(b[:2])
					return errors.New("disk failure")
				}
				return writeScaffoldFiles(f, b)
			})
			if err == nil || !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
				t.Fatal("nested/middleware rollback failed", err)
			}
		})
	}
}
func TestScaffoldSafetyProjectConcurrentAndTrailingSeparator(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "my-api") + string(filepath.Separator)
	results := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- InitProject(target) }()
	}
	wg.Wait()
	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("got %d project winners", wins)
	}
	before := scaffoldSnapshot(t, root)
	if InitProject(target) == nil || !reflect.DeepEqual(before, scaffoldSnapshot(t, root)) {
		t.Fatal("existing project modified")
	}
}

func TestScaffoldSafetyNumericProjectName(t *testing.T) {
	if err := InitProject(filepath.Join(t.TempDir(), "123-api")); err != nil {
		t.Fatal(err)
	}
}

func TestScaffoldSafetyRollbackPreservesTruncatedCompletedFile(t *testing.T) {
	root := t.TempDir()
	plan, err := planFunction("catalog", "sample", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	var edit []byte
	err = writeScaffoldPlans(root, []scaffoldPlan{plan}, func(f *os.File, data []byte) error {
		calls++
		if calls == 2 {
			p := filepath.Join(root, plan.target, "contracts.go")
			content, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			edit = content[:5]
			if e = os.WriteFile(p, edit, 0644); e != nil {
				return e
			}
			return errors.New("injected failure after developer edit")
		}
		return writeScaffoldFiles(f, data)
	})
	if err == nil {
		t.Fatal("expected failure")
	}
	actual, err := os.ReadFile(filepath.Join(root, plan.target, "contracts.go"))
	if err != nil {
		t.Fatal("developer edit deleted", err)
	}
	if string(actual) != string(edit) {
		t.Fatal("developer edit changed")
	}
}
