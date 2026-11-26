package rpc

import (
	"bytes"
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
	if bytes.HasPrefix(ctx.Request.Header.ContentType(), []byte("multipart/form-data")) {
		// Fasthttp may already hold a parsed multipart form. PostBody would
		// reconstruct an entire upload-sized buffer merely to obtain its size.
		// Count the same representation without retaining it; never trust an
		// understated Content-Length, including on externally supplied contexts.
		counter := bodySizeCounter{limit: limit}
		err := ctx.Request.BodyWriteTo(&counter)
		if counter.exceeded {
			return tooLarge()
		}
		if err != nil {
			return NewError(ErrInternal, "Failed to read cached multipart body")
		}
		return nil
	}
	if int64(len(ctx.PostBody())) > limit {
		return tooLarge()
	}
	return nil
}

// bodySizeCounter bounds writes without allocating or retaining uploaded bytes.
// Once exceeded, the writer stops serialization before reading the rest of a file.
type bodySizeCounter struct {
	limit    int64
	size     int64
	exceeded bool
}

func (c *bodySizeCounter) Write(p []byte) (int, error) {
	if int64(len(p)) > c.limit-c.size {
		c.exceeded = true
		return 0, io.ErrShortWrite
	}
	c.size += int64(len(p))
	return len(p), nil
}
