# Runtime compatibility matrix

| Surface | Node/Bun | Go |
|---|---|---|
| Published-release tested toolchains | Node 24.15; Bun 1.3.11-canary.1 | Go 1.27.4, macOS arm64 |
| Public distribution | core/initializer 2.0.1; client 2.0.0 | /v2 module v2.0.1 |
| Dispatch | filesystem registry | explicit registration/imports |
| Middleware schemas | runtime validation and docs | documentation; middleware enforces policy |
| Input schemas | TypeBox + physical file helpers | native schema builders |
| Raw-core docs default | on outside production | off unless enabled |
| Generated docs default | on outside production | on outside production |
| Generated explicit docs=false in development | env flag alone does not disable; app.docs=false does | DOCS_ENABLED=false disables |
| JSON omission / explicit null | {} /null | {} /nil |
| Missing optional / null | distinct unless nullable union | Optional permits both |
| File arrays | supported; completion order not a stable contract | supported |
| HTTP application errors | 200 default | 200 default |
| Transports | seven adapters + Fetch | fasthttp/net-http + stdio/Unix IPC |
| Worker threads | module-level opt-in | no equivalent function worker flag |

Schema vocabularies, number/serialization details and in-process return types are
not implementation-identical. Physical Hermes file I/O and every older React peer
version are not certified by JS tests. Never claim zero buffering or cancellation
rollback. [Shared protocol](../internals/protocol.md).
