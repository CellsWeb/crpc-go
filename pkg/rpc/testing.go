package rpc

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
)

// TestOptions configures test execution parameters
type TestOptions struct {
	Headers  map[string]string
	ClientIP string
}

// TestCaller provides direct in-process RPC test execution with zero network socket binding
type TestCaller struct {
	app            *CoreRPC
	defaultOptions TestOptions
}

// InjectFilesForTest exposes injectFilesIntoStruct for test suites
func InjectFilesForTest(target any, raw map[string]any) {
	injectFilesIntoStruct(target, raw)
}

// NewTestCaller initializes a TestCaller
func NewTestCaller(app *CoreRPC, defaultOptions ...TestOptions) *TestCaller {
	opts := TestOptions{}
	if len(defaultOptions) > 0 {
		opts = defaultOptions[0]
	}
	return &TestCaller{
		app:            app,
		defaultOptions: opts,
	}
}

// Call executes the RPC function in-process, unwraps data into outputTarget or returns an AppError
func (tc *TestCaller) Call(functionKey string, input any, outputTarget any) error {
	return tc.app.CallInMemory(functionKey, input, outputTarget, CallOptions{
		Headers:  tc.defaultOptions.Headers,
		ClientIP: tc.defaultOptions.ClientIP,
	})
}

// CallRaw executes the RPC function in-process and returns the full ResponseEnvelope (status, code, details, meta)
func (tc *TestCaller) CallRaw(functionKey string, input any, customOpts ...TestOptions) (response *ResponseEnvelope, callErr error) {
	opts := tc.defaultOptions
	if len(customOpts) > 0 {
		if customOpts[0].Headers != nil {
			opts.Headers = customOpts[0].Headers
		}
		if customOpts[0].ClientIP != "" {
			opts.ClientIP = customOpts[0].ClientIP
		}
	}

	start := time.Now()
	reqID := generateRequestID()
	defer func() {
		if value := recover(); value != nil {
			appErr := projectError(recoveredPanic(value), reqID)
			response = &ResponseEnvelope{Status: "error", Code: appErr.Code, Message: appErr.Message, Meta: ResponseMeta{RequestID: reqID, DurationMs: float64(time.Since(start).Microseconds()) / 1000.0}}
			callErr = nil
		}
	}()
	if err := tc.app.ValidateIntegrity(); err != nil {
		appErr := projectError(err, reqID)
		return &ResponseEnvelope{Status: "error", Code: appErr.Code, Message: appErr.Message, Meta: ResponseMeta{RequestID: reqID, DurationMs: float64(time.Since(start).Microseconds()) / 1000.0}}, nil
	}

	tc.app.mu.RLock()
	fn, exists := tc.app.functions[functionKey]
	tc.app.mu.RUnlock()

	if !exists {
		return &ResponseEnvelope{
			Status:  "error",
			Code:    ErrNotFound,
			Message: fmt.Sprintf("Function %q not found", functionKey),
			Meta: ResponseMeta{
				RequestID:  reqID,
				DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
			},
		}, nil
	}

	ctx := &Context{
		store:     make(map[string]any),
		requestID: reqID,
		headers:   opts.Headers,
		clientIP:  opts.ClientIP,
		path:      tc.app.config.RpcPath,
	}
	defer ctx.Cleanup()
	if ctx.headers == nil {
		ctx.headers = make(map[string]string)
	}

	// Run middlewares
	for _, attachment := range fn.Middlewares {
		mw, ok := tc.app.middlewares[attachment.Name]
		if !ok {
			return &ResponseEnvelope{
				Status:  "error",
				Code:    ErrInternal,
				Message: fmt.Sprintf("Middleware %q missing", attachment.Name),
				Meta: ResponseMeta{
					RequestID:  reqID,
					DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
				},
			}, nil
		}
		if err := mw.Handler(ctx, ctx.headers, attachment.Options); err != nil {
			appErr := projectError(err, reqID)
			return &ResponseEnvelope{
				Status:  "error",
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
				Meta: ResponseMeta{
					RequestID:  reqID,
					DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
				},
			}, nil
		}
	}

	// Preserve JSON shapes and native values in non-nil maps, as in CallInMemory.
	var rawData any
	if input != nil {
		switch v := input.(type) {
		case map[string]any:
			if v != nil {
				rawData = v
			}
		default:
			bytes, err := json.Marshal(input)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(bytes, &rawData); err != nil {
				return nil, err
			}
		}
	}

	// Validate input schema if present
	if fn.InputSchema != nil {
		validationErrors := schema.Validate(fn.InputSchema, rawData, "")
		if len(validationErrors) > 0 {
			return &ResponseEnvelope{
				Status:  "error",
				Code:    ErrValidation,
				Message: fmt.Sprintf("Input validation failed: %d field error(s)", len(validationErrors)),
				Details: validationErrors,
				Meta: ResponseMeta{
					RequestID:  reqID,
					DurationMs: float64(time.Since(start).Microseconds()) / 1000.0,
				},
			}, nil
		}
	}

	// Execute handler
	result, err := fn.Handler(ctx, rawData)
	duration := float64(time.Since(start).Microseconds()) / 1000.0

	if err != nil {
		appErr := projectError(err, reqID)
		return &ResponseEnvelope{
			Status:  "error",
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
			Meta: ResponseMeta{
				RequestID:  reqID,
				DurationMs: duration,
			},
		}, nil
	}

	return &ResponseEnvelope{
		Status: "ok",
		Data:   result,
		Meta: ResponseMeta{
			RequestID:  reqID,
			DurationMs: duration,
		},
	}, nil
}
