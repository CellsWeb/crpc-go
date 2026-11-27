# Optional application recipes

These recipes are ordinary application code. Auth, identity, rate limiting and
storage policies are developer-defined; starter files are not privileged runtime
features. Start with the [neutral middleware guide](middlewares.md).

| I want to… | Starting point |
|---|---|
| Build my first endpoint | [Quickstart](quickstart.md) |
| Verify a service key | [Optional credential recipe](authentication.md) |
| Choose a request-rate policy | [Optional rate-limit recipe](rate-limiting.md) |
| Pass metadata between middleware | [Context](context.md) |
| Reject unknown fields | [Schema rules](schemas.md) |
| Handle text + files | [Uploads](uploads.md) |
| Put a reverse proxy in front | [CORS and proxy trust](security-configuration.md) |
| Tune resource limits | [Limits](limits.md) |
| Test without a socket | [In-process testing](testing.md) |
| Use React queries/mutations | [React](https://cellsweb.github.io/crpc-node/react/) |
| Call Go over a Unix socket | [Node–Go IPC](https://cellsweb.github.io/crpc-go/node-ipc/) |
| Find a precise option/default | [Complete reference](api-reference.md) |

Storage helpers are application utilities, not permanent ownership of request
uploads. Save during the owning execution and choose your storage lifecycle.
Go's storage ModeS3 constant does not add a cloud uploader: the current utility
writes local files. Node's generated application storage supports its own configured
providers; do not infer identical storage APIs from transport parity.
