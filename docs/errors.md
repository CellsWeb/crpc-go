# Handle structured errors

Inspect the envelope, not only the HTTP status. Successful handling of an
application error returns HTTP 200 by default in both runtimes.

```json
{"status":"error","code":"validation_error","message":"Input validation failed"}
```

| Result | Meaning |
|---|---|
| status=ok | data is the application result; meta may carry tracing |
| status=error | code/message; optional details/meta |
| validation_error | invalid caller input |
| unauthorized / forbidden | application access policy |
| schema_mismatch | handler output violates the server contract |
| internal_error | sanitized unknown failure; inspect private correlated logs |
| transport/framing failure | may have non200 status under the transport contract |

Node uses AppError(ErrorCode,…); Go uses rpc.NewError / NewValidationError.
UseHttpStatusCodes/useHttpStatusCodes is opt-in; it does not alter the error envelope.
Do not place secrets in deliberately public error details/messages. Exactly-once
telemetry does not promise successful serialization when encoding fails.
[Exact code vocabulary/mappings](reference/errors.md) · [Client errors](https://cellsweb.github.io/crpc-node/client-errors/).
