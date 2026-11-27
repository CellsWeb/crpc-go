# Follow one RPC request

The server selects registered code and middleware. Caller JSON supplies input,
not executable routes, identity or permission to skip checks.

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP adapter
    participant R as Registry
    participant M as Middleware
    participant V as Schema validator
    participant F as Function
    C->>H: POST /rpc namespace, functionName, data
    H->>H: Bound body and validate routing
    H->>R: Resolve function key
    R-->>H: Function and ordered attachments
    H->>M: Run configured application middleware
    M-->>H: Trusted context or error
    H->>V: Validate input
    V->>F: Typed/validated input
    F-->>V: Application result
    V-->>H: Validate output
    H-->>C: ok/data or error/code/message
    H->>H: Finalize owned resources
```

## Registration and readiness

```mermaid
flowchart LR
    N[Node filesystem run/constants/middlewares] --> R[Registry]
    G[Go explicit imports and registration] --> R
    R --> I[Automatic integrity validation]
    I -->|valid| S[Serving and invocation]
    I -->|invalid| E[Fail readiness before dispatch]
```

## Middleware and schemas

```mermaid
flowchart LR
    H[Headers] --> A[First attachment]
    A --> B[Next attachment]
    B --> V[Input schema]
    V --> F[Handler]
    F --> O[Output schema]
    O --> E[Envelope]
    A -->|error| X[Stop execution]
    B -->|error| X
    V -->|invalid| X
    O -->|invalid| X
```

Node validates middleware header/options schemas. Go's middleware schemas are
metadata; the middleware performs its actual checks. Schemas never replace
application authorization.

## Multipart routing and ownership

```mermaid
flowchart TD
    A[Multipart request] --> B{Both routing headers?}
    B -->|yes| C[Resolve route and run attached middleware]
    B -->|neither| D[Read routing text parts before file parts]
    B -->|only one| X[Reject]
    D --> C
    C -->|allowed| P[Bounded parse and temporary files]
    C -->|denied| X
    P --> Q[Verify body routing agrees with headers]
    Q --> V[Validate and invoke]
    Q -->|conflict or duplicate| X
    V --> T[Execution settles]
    T --> Z[Cleanup framework-owned uploads]
    X --> Z
```

Fetch/runtime buffering can occur before fallback authorization; the guarantee is
about saving framework-owned files, not zero network/runtime memory. Canceling
an await is not rollback. Detailed proofs belong in [protocol internals](internals/protocol.md).
