# Fix a failing integration

| Symptom | Check first |
|---|---|
| Unknown function | key/namespace, registered import (Go), discovered run module (Node), stale compiled path |
| Startup integrity failure | duplicate logical names, missing middleware, broken companion imports |
| HTTP 200 but request failed | response status/code; use SDK RpcError handling |
| Upload rejected | both routing headers, body consistency, text routing before files, limits |
| Spoofed/unknown IP | real socket peer and explicit trusted proxy IP/CIDRs |
| Missing auth context | middleware attachment/order and verified credentials |
| Docs missing in production | global docs setting and correct runtime-specific env parser |
| React keeps fetching | stable client/provider, changing query inputs, Strict Mode; no shared cache exists |
| Go required output rejects nil | declare Optional deliberately or return a valid required result |
| Lost temporary file | persist before execution finishes; do not pass request paths to background work |
| IPC pending request fails | connection-level error/close/malformed JSON; reconnect later, never auto-replay |

Use an actual failing fixture and assert envelope content, handler execution and
resource cleanup. [Testing](testing.md) · [Migration](hardening-migration.md).
