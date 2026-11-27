package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FunctionSpec represents a function specification for batch or CLI generation
type FunctionSpec struct {
	Namespace    string   `json:"namespace"`
	FunctionName string   `json:"functionName"`
	Multipart    bool     `json:"multipart,omitempty"`
	Middlewares  []string `json:"middlewares,omitempty"`
}

func planFunction(namespace, functionName string, isMultipart bool, middlewares []string) (scaffoldPlan, error) {
	ns := strings.TrimSpace(namespace)
	fn := strings.TrimSpace(functionName)
	if !scaffoldName.MatchString(ns) || !validScaffoldName(fn) {
		return scaffoldPlan{}, fmt.Errorf("invalid namespace or functionName: use names, not paths")
	}
	for _, name := range middlewares {
		if !validScaffoldName(name) {
			return scaffoldPlan{}, fmt.Errorf("invalid middleware name %q", name)
		}
	}
	packageName := sanitizePackageName(fn)
	return scaffoldPlan{target: filepath.Join("functions", ns, fn), files: []scaffoldFile{
		{"contracts.go", generateContractsCode(packageName, ns, fn, isMultipart)},
		{"middlewares.go", generateMiddlewaresCode(packageName, middlewares)},
		{"run.go", generateRunCode(packageName, isMultipart)},
	}}, nil
}

// ScaffoldFunction creates a new target exclusively; existing targets are refused.
func ScaffoldFunction(baseDir, namespace, functionName string, isMultipart bool, middlewares []string) error {
	plan, err := planFunction(namespace, functionName, isMultipart, middlewares)
	if err != nil {
		return err
	}
	if err = writeScaffoldPlans(baseDir, []scaffoldPlan{plan}, writeScaffoldFiles); err != nil {
		return err
	}
	fmt.Printf("✓ Scaffolded function %s.%s at %s\n", strings.TrimSpace(namespace), strings.TrimSpace(functionName), filepath.Join(baseDir, plan.target))
	return nil
}

func planMiddleware(name, description string) (scaffoldPlan, error) {
	mwName := strings.TrimSpace(name)
	if !validScaffoldName(mwName) {
		return scaffoldPlan{}, fmt.Errorf("invalid middleware name: use a name, not a path")
	}
	if description == "" {
		description = fmt.Sprintf("Middleware %s", mwName)
	}

	packageName := sanitizePackageName(mwName)

	// 1. constants.go
	constantsCode := fmt.Sprintf(`package %s

import "github.com/CellsWeb/crpc-go/v2/pkg/schema"

type Options struct {
	// Add custom middleware options here
}

var OptionsSchema = schema.Object(map[string]*schema.SchemaRule{
	// Add configurable options schema here
})

var HeadersSchema = schema.Object(map[string]*schema.SchemaRule{
	// Add required HTTP headers schema here
})
`, packageName)

	// 2. run.go
	runCode := fmt.Sprintf(`package %s

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func init() {
	rpc.RegisterMiddleware("%s", "%s", Run, OptionsSchema, HeadersSchema)
}

func Run(ctx *rpc.Context, headers map[string]string, options map[string]any) error {
	// Middleware business logic: validate headers or inject context
	// Return rpc.NewError(rpc.ErrUnauthorized, "...") to fail closed immediately
	return nil
}
`, packageName, mwName, description)
	return scaffoldPlan{target: filepath.Join("middlewares", mwName), files: []scaffoldFile{{"constants.go", constantsCode}, {"run.go", runCode}}}, nil
}

// ScaffoldMiddleware creates a new middleware without replacing existing files.
func ScaffoldMiddleware(baseDir, name, description string) error {
	plan, err := planMiddleware(name, description)
	if err != nil {
		return err
	}
	if err = writeScaffoldPlans(baseDir, []scaffoldPlan{plan}, writeScaffoldFiles); err != nil {
		return err
	}
	fmt.Printf("✓ Scaffolded middleware %s at %s\n", strings.TrimSpace(name), filepath.Join(baseDir, plan.target))
	return nil
}

// ScaffoldBatch processes a JSON array of FunctionSpecs
func ScaffoldBatch(baseDir string, specs []FunctionSpec) error {
	plans := make([]scaffoldPlan, 0, len(specs))
	for _, s := range specs {
		plan, err := planFunction(s.Namespace, s.FunctionName, s.Multipart, s.Middlewares)
		if err != nil {
			return err
		}
		plans = append(plans, plan)
	}
	if err := writeScaffoldPlans(baseDir, plans, writeScaffoldFiles); err != nil {
		return err
	}
	for i, plan := range plans {
		fmt.Printf("✓ Scaffolded function %s.%s at %s\n", strings.TrimSpace(specs[i].Namespace), strings.TrimSpace(specs[i].FunctionName), filepath.Join(baseDir, plan.target))
	}
	return nil
}

// ScaffoldBatchFromFile reads a JSON spec file and scaffolds functions
func ScaffoldBatchFromFile(baseDir, filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed reading batch file %s: %w", filePath, err)
	}

	var specs []FunctionSpec
	if err := json.Unmarshal(data, &specs); err != nil {
		return fmt.Errorf("failed parsing batch JSON: %w", err)
	}

	return ScaffoldBatch(baseDir, specs)
}

func sanitizePackageName(name string) string {
	clean := strings.ReplaceAll(name, ".", "_")
	clean = strings.ReplaceAll(clean, "-", "_")
	return strings.ToLower(clean)
}

func generateContractsCode(pkg, ns, fn string, isMultipart bool) string {
	cType := "application/json"
	if isMultipart {
		cType = "multipart/form-data"
		return fmt.Sprintf(`package %s

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

const (
	Namespace    = %q
	FunctionName = %q
	ContentType  = %q
)

var Metadata = rpc.FunctionMetadata{
	Description: "Handler for %s.%s",
	Tags:        []string{%q, "upload"},
}

type Input struct {
	Name   string            `+"`"+`json:"name" doc:"User display name"`+"`"+`
	Avatar *rpc.UploadedFile `+"`"+`json:"avatar" doc:"Uploaded avatar image"`+"`"+`
}

type Output struct {
	Success   bool   `+"`"+`json:"success"`+"`"+`
	AvatarURL string `+"`"+`json:"avatarUrl"`+"`"+`
}
`, pkg, ns, fn, cType, ns, fn, ns)
	}

	return fmt.Sprintf(`package %s

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

const (
	Namespace    = %q
	FunctionName = %q
	ContentType  = %q
)

var Metadata = rpc.FunctionMetadata{
	Description: "Handler for %s.%s",
	Tags:        []string{%q},
}

type Input struct {
	ID string `+"`"+`json:"id" doc:"Target resource identifier"`+"`"+`
}

type Output struct {
	ID        string `+"`"+`json:"id"`+"`"+`
	Status    string `+"`"+`json:"status"`+"`"+`
	Timestamp int64  `+"`"+`json:"timestamp"`+"`"+`
}
`, pkg, ns, fn, cType, ns, fn, ns)
}

func generateMiddlewaresCode(pkg string, middlewares []string) string {
	var mwLines strings.Builder
	for _, m := range middlewares {
		mwLines.WriteString(fmt.Sprintf("\n\t\trpc.M(%q, map[string]any{}),", m))
	}
	if len(middlewares) > 0 {
		mwLines.WriteString("\n\t")
	}

	return fmt.Sprintf(`package %s

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

var Middlewares = rpc.DefineMiddlewares(%s)
`, pkg, mwLines.String())
}

func generateRunCode(pkg string, isMultipart bool) string {
	returnStatement := `return &Output{
		ID:        input.ID,
		Status:    "active",
		Timestamp: time.Now().Unix(),
	}, nil`

	if isMultipart {
		returnStatement = `avatarURL := ""
	if input.Avatar != nil {
		avatarURL = "/uploads/" + input.Avatar.Filename()
	}
	return &Output{
		Success:   true,
		AvatarURL: avatarURL,
	}, nil`
	}

	return fmt.Sprintf(`package %s

import (
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func init() {
	rpc.Register(rpc.FunctionConfig[Input, Output]{
		Namespace:    Namespace,
		FunctionName: FunctionName,
		ContentType:  ContentType,
		Metadata:     Metadata,
		Middlewares:  Middlewares,
		Handler:      Run,
	})
}

func Run(ctx *rpc.Context, input Input) (*Output, error) {
	_ = time.Now()
	%s
}
`, pkg, returnStatement)
}
