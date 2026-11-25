package rpc

import (
	"errors"
	"io"
	"math"
	"net/http"

	"github.com/valyala/fasthttp"
)

// Read only at the actual RPC intake point. Header-routed multipart requests can
// still reject authorization before touching the adapter's incoming body stream.
// PostBody alone discards stream-read errors, so it cannot enforce this boundary.
func (app *CoreRPC) readRPCBody(ctx *fasthttp.RequestCtx) error {
	limit := int64(app.config.MaxRequestBodySize)
	tooLarge := func() error { return NewError(ErrPayloadTooLarge, "Request body exceeds configured maximum size") }
	if int64(ctx.Request.Header.ContentLength()) > limit {
		return tooLarge()
	}
	if ctx.Request.IsBodyStream() {
		readLimit := limit
		if readLimit < math.MaxInt64 {
			readLimit++
		}
		body, err := io.ReadAll(io.LimitReader(ctx.Request.BodyStream(), readLimit))
		closeErr := ctx.Request.CloseBodyStream()
		var sizeErr *http.MaxBytesError
		if int64(len(body)) > limit || errors.As(err, &sizeErr) {
			return tooLarge()
		}
		if err != nil || closeErr != nil {
			return NewError(ErrInvalidBody, "Failed to read complete request body")
		}
		ctx.Request.SetBodyRaw(body)
	}
	if int64(len(ctx.PostBody())) > limit {
		return tooLarge()
	}
	return nil
}
