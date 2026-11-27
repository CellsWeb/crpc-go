# Go error codes

All handled RPC application errors use HTTP200 unless UseHttpStatusCodes=true.

| Constants | Codes / opt-in status |
|---|---|
| ErrValidation / ErrInvalidBody / ErrInvalidContentType | validation_error /invalid_body /invalid_content_type →400 |
| ErrUnauthorized / ErrForbidden | unauthorized →401 /forbidden →403 |
| ErrNotFound / ErrFunctionNotFound | not_found /function_not_found →404 |
| ErrConflict | conflict →409 |
| ErrPayloadTooLarge | payload_too_large →413 |
| ErrRateLimited | rate_limited →429 |
| ErrTimeout | timeout →504 |
| ErrInternal / ErrSchemaMismatch | internal_error /schema_mismatch →500 |

Use rpc.NewError(code,message) for public application failures and
rpc.NewValidationError(message,details) for field errors. Unexpected errors,
panics and internal_error messages are sanitized at client boundaries. Node's
queue_full is not a Go worker-queue feature. IPC uses its existing error string
bridge envelope, not the HTTP envelope. [Errors](../errors.md) · [API types](rpc.md).
