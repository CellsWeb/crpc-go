package rpc_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestP1ErrorProjection(t *testing.T) {
	const secret = "postgres://admin:secret@internal-db/private/path"
	internal := rpc.NewValidationError(secret, []rpc.ValidationErrorDetail{{Path: "private/path", Message: secret}})
	internal.Code = rpc.ErrInternal
	operational := rpc.NewValidationError("safe validation", []rpc.ValidationErrorDetail{{Path: "name", Message: "required"}})
	cases := []struct {
		name          string
		err           error
		code, message string
	}{
		{"unexpected", errors.New(secret), rpc.ErrInternal, "An unexpected error occurred on the server."},
		{"internal", internal, rpc.ErrInternal, "An unexpected error occurred on the server."},
		{"operational", operational, rpc.ErrValidation, "safe validation"},
		{"wrapped", fmt.Errorf("private wrapper: %w", operational), rpc.ErrValidation, "safe validation"},
	}
	var diagnostics bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&diagnostics)
	defer log.SetOutput(previous)
	for _, mapped := range []bool{false, true} {
		app := p1App(t, mapped)
		for _, tc := range cases {
			app.RegisterFunction(p1Fn(tc.name, func(*rpc.Context, any) (any, error) { return nil, tc.err }))
		}
		mwErr := errors.New(secret)
		app.RegisterMiddleware("guard", "", func(*rpc.Context, map[string]string, map[string]any) error { return mwErr }, nil, nil)
		protected := p1Fn("middleware", func(*rpc.Context, any) (any, error) { t.Error("middleware failure reached handler"); return nil, nil })
		protected.Middlewares = rpc.DefineMiddlewares(rpc.M("guard", nil))
		app.RegisterFunction(protected)
		server := httptest.NewServer(app.NetHTTPHandler())
		for _, tc := range append(cases, struct {
			name          string
			err           error
			code, message string
		}{"middleware", mwErr, rpc.ErrInternal, "An unexpected error occurred on the server."}) {
			t.Run(fmt.Sprintf("mapped_%v/%s", mapped, tc.name), func(t *testing.T) {
				wire := `{"namespace":"security","functionName":"` + tc.name + `","data":{}}`
				resp, err := http.Post(server.URL+"/rpc", "application/json", strings.NewReader(wire))
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				if err != nil {
					t.Fatal(err)
				}
				var out rpc.ResponseEnvelope
				if err := json.Unmarshal(body, &out); err != nil {
					t.Fatal(err)
				}
				expectedHTTP := 200
				if mapped {
					expectedHTTP = 400
					if tc.code == rpc.ErrInternal {
						expectedHTTP = 500
					}
				}
				if out.Code != tc.code || out.Message != tc.message || resp.StatusCode != expectedHTTP || strings.Contains(string(body), secret) {
					t.Errorf("unsafe HTTP projection: %s HTTP%d", body, resp.StatusCode)
				}
				if tc.code == rpc.ErrInternal && (!strings.Contains(diagnostics.String(), secret) || !strings.Contains(diagnostics.String(), out.Meta.RequestID) || out.Meta.RequestID == "") {
					t.Error("missing correlated internal diagnostic")
				}
				raw, err := rpc.NewTestCaller(app).CallRaw("security."+tc.name, nil)
				if err != nil || raw.Code != tc.code || raw.Message != tc.message {
					t.Errorf("unsafe CallRaw: %+v %v", raw, err)
				}
				callErr := app.CallInMemory("security."+tc.name, nil, nil)
				var ae *rpc.AppError
				if !errors.As(callErr, &ae) || ae.Code != tc.code || ae.Message != tc.message {
					t.Errorf("unsafe CallInMemory: %v", callErr)
				}
				if tc.code == rpc.ErrInternal && (len(out.Details) != 0 || len(raw.Details) != 0 || len(ae.Details) != 0) {
					t.Error("internal details leaked")
				}
				if tc.code == rpc.ErrValidation && (len(out.Details) != 1 || len(raw.Details) != 1) {
					t.Error("operational details lost")
				}
			})
		}
		server.Close()
	}
	if internal.Message != secret || len(internal.Details) != 1 {
		t.Error("projection mutated internal application error")
	}
	if operational.Message != "safe validation" || len(operational.Details) != 1 {
		t.Error("projection mutated application error")
	}
}
