# Go CLI commands and flags

## Release availability

These pages describe the integrated, independently verified scaffolder fix; it is
**not included in the published v2.0.0 tools**. v2.0.0 itself is already published.
Commands using `@latest` below are intended for use after fixed releases become
available. This integration does not assign or publish a new version.

**Deployment gate:** publish and publicly verify the fixed core/initializer and
Go CLI before deploying these guides. Until then, use this candidate only in an
explicit private test environment. [Historical behavior and migration](migration.md#scaffolder-safety-migration).

## Non-destructive generation

`init`, `create:function` and `create:middleware` create **new targets only**. An
existing directory (even empty), file or symlink is refused with a nonzero CLI
exit. There is no merge, force or overwrite mode. Manually review, remove or
rename the existing target before rerunning. An existing namespace parent is
allowed. The exported scaffold functions return an error for the same conflicts.

Function batch/file generation preflights every name, target and duplicate before
writing. On I/O failure, cleanup removes only unchanged artifacts created by that
invocation. Edited/injected files and nonempty directories are retained when
ownership is uncertain. Generation is not an update command.


```sh
crpc-go init my-api
crpc-go create:function --ns catalog --name get
crpc-go create:function --ns media --name upload --multipart
crpc-go create:middleware --name tenantResolver --desc 'Resolve application metadata'
crpc-go build
crpc-go version
```

| Command | Arguments / defaults |
|---|---|
| init | project directory required; writes standalone /v2 application |
| create:function | --ns and --name required; --multipart=false |
| create:function --batch | JSON array of FunctionSpec; takes priority over --file |
| create:function --file | JSON spec path |
| create:middleware | --name required; --desc defaults empty |
| dev | development watcher/restart; no .env loader |
| build | go build -ldflags=-s -w -o dist/server cmd/server/main.go |
| version / --version / -v | prints crpc-go v2.0.0 |

FunctionSpec has `namespace`, `functionName`, `multipart` and `middlewares` fields matching
its source JSON tags. Inspect [reference](reference/cli.md) for the exact struct,
flag defaults and source locations. New packages must be imported/registered;
scaffolding alone is not Node-style discovery. There is no Go --middlewares flag
for single-function CLI mode and no function-level worker flag.

Go's flag parser expects flags after the command, before extra positional values.
No hidden interactive prompts or unsupported Go authentication flags are documented.
[Generated project layout](project-structure.md) · [SDK version selection](internals/tooling.md).

!!! warning "Current generator limitations"
    create:function without flags prints usage and exits1: no wizard exists.
    Existing final targets are refused, including empty folders; no replacement
    prompt or override exists. Import new packages explicitly. Context dependencies
    are ordered application attachments, not declarations discovered by the CLI.
    The missing wizard and dependency inference remain separate capabilities.
