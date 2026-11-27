# Handle multipart uploads

Declare multipart content and a file schema, then persist needed bytes before the
framework cleans request-owned resources.

```go
input := schema.Object(map[string]*schema.SchemaRule{
    "files": schema.Array(schema.File().MaxSize(1_000_000).AllowedMimes("text/plain")).MaxFiles(3),
})
// Assign input to FunctionDefinition.InputSchema and set ContentType:
// "multipart/form-data". The handler reads *rpc.UploadedFile values.
```

| UploadedFile API | Result |
|---|---|
| Filename / OriginalFilename | sanitized / original name |
| Size / MimeType | byte count / detected or declared MIME |
| DeclaredMimeType / DetectedMimeType | explicit provenance fields |
| Bytes / Reader | read bytes / streaming reader; close your reader |
| SaveTo | persist a copy during execution |
| TempPath | temporary backing path, not permanent storage |
| Cleanup | releases this file; incoming framework resources are already lifecycle-owned |

Top-level files/direct arrays are supported. The request envelope and routing
headers follow the [shared upload contract](https://cellsweb.github.io/crpc-node/uploads/):
both routing headers or neither, body consistency, fallback text parts before files.
Native fasthttp is transport-buffered and then application-streamed; the net/http
adaptor is not an end-to-end unbuffered parser. Config.MaxRequestBodySize bounds
intake, MaxMultipartFiles defaults20. Request-owned resources are cleaned after
success/error/panic across HTTP, CallInMemory, CallRaw and IPC. Caller-owned files
are not implicitly deleted.

[Multipart API](reference/rpc.md) · [Limits](limits.md) · [Storage utilities](reference/utilities.md).
