# Changelog

## 2.0.1 — release candidate, not yet published

- Refuse existing project, function and middleware destinations, including empty
  directories, files and symlinks. No force/overwrite, replacement prompt or
  automatic backup is supported. Existing namespace parents remain allowed.
- Share exclusive directory/file creation, batch preflight and ownership-aware
  rollback across shipped CLI and programmatic entrypoints. Preserve externally
  edited/injected files; never recursively remove uncertain developer trees.
- Restore CLI-first onboarding, annotated generated files and neutral ordered
  application middleware examples. Auth/rate-limit starters remain application code.
- **Migration:** scripts that precreate final targets or regenerate into customized
  code must change. Manually review, preserve important work, then rename or remove
  a conflicting target before rerunning. This is not backward-compatible with
  destructive regeneration workflows.
- Prepare /v2 module and CLIv2.0.1. CLI display and source fallback selectv2.0.1;
  a versioned installation selects its own module version. No tag is created here.
- No RPC protocol/runtime, middleware execution, schema, HTTP status or IPC change.
- Publication and documentation deployment require independent review, explicit
  maintainer approval and fresh public-install verification. See
  [scaffolder migration](docs/migration.md#scaffolder-safety-migration).

## 2.0.0 — published

- Coordinated major release for fail-closed registry integrity, explicit trusted
  proxy configuration, bounded intake/worker queues and upload ownership.
- Preserve single-endpoint RPC, schemas, middleware and default HTTP 200 errors.
- Validate malformed client envelopes and stabilize React callbacks/query keys.
- Node packages and generated core dependency target 2.0.0; Go uses `/v2`, with
  matching CLI version and generated SDK selection.
- Retain verified Go multipart allocation optimization. Accept documented Bun
  Fetch stream-bounding overhead; no rejected optimization prototype is included.
- See [migration](docs/hardening-migration.md) before upgrading. Public npm and
  Go proxy/checksum installations were verified.

## v1.0.2

- Raise ServeStdio's implicit 64 KiB Scanner ceiling to the existing 2,097,152-byte
  IPC line limit, counting LF/CRLF delimiters. One bounded lookahead byte preserves
  exact-limit final EOF lines without accepting oversized frames.
- Preserve bufio.ErrTooLong, malformed JSON responses, native/Unix framing and
  parent-owned process lifecycle. No public API, middleware or wire change.
- CLI reports v1.0.2; installing it from the versioned v1.0.2 module generates an
  SDK v1.0.2 dependency. Source/VCS builds retain the actual v1.0.0 fallback;
  use an explicit workspace for local candidate development.


## v1.0.1 — released

Public module and CLI v1.0.1 include the following changes. The historical
v1.0.0 tag is unchanged and predates these fixes.

- Reject duplicate multipart routing headers before middleware/handler dispatch.
- Preserve arbitrary JSON shapes in in-memory calls, Unix IPC and TestCaller.
  HTTP preserves explicit null; omitted HTTP data still defaults to `{}`.
- Bound IPC frames at 2,097,152 bytes. Newline counts toward the JSON-Lines limit;
  the four-byte prefix is separate from the length-framed payload maximum.
- Node IPC example rejects pending calls promptly on connection close, anonymous
  connection errors and malformed response JSON; cleanup/reconnection never
  automatically replays a failed call.
- Generated documentation honors exported DOCS_ENABLED/DOCS_PATH. Standalone
  projects no longer require a parent SDK checkout. Installed CLIs select their
  module version; source/VCS builds still retain the older v1.0.0 fallback.
  Use an explicit workspace for deliberate local SDK development.
- Remove documentation badges, retain ignored deprecated IsPublic metadata,
  and publish structural middleware schemas without configured secret values.
- CLI display version1.0.1 matches the public release. Versioned installs
  select SDK v1.0.1; the source-build fallback mechanism is unchanged.

## Migration

Use Go >=1.27.4. Authenticate in middleware for HTTP, in-process calls and IPC;
remote `skipMiddlewares`/context fields do not establish trusted identity.
Omit HTTP data or send `{}` when an empty object is intended. Nullable schemas
must explicitly allow null. Application errors retain HTTP 200 by default;
standard HTTP mapping remains opt-in.

Keep machine-specific Go workspaces local. Install the versioned v1.0.2
CLI/module version for the hardened standalone dependency.
Preserve old tags and verify the public module proxy before claiming a successful
released installation. See the Node repository's release plan for coordinated
package order and approval gates.
