# Maintain the documentation inventory

These scripts inspect source and build documentation; they do not modify SDK
implementations, registration, dependencies or published packages. Run from the
repository root. The generated JSON records include identifiers, signatures,
source locations, allowed values, defaults, required status, runtime applicability,
reference anchors, prior mentions and example/test links.

## Go source census

```sh
go run docs/tools/inventory.go
python3 docs/tools/render-reference.py
```

The standard-library AST walker collects exported SDK declarations/methods/fields
and CLI implementation declarations. CLI implementation exports are labeled as
such, not recommended application imports. supplement.json records source-checked
CLI flags, environment intake and the maintained TypeScript IPC example client.

## Validate paired sites

Build this and the sibling site before checking cross-runtime links:

```sh
mkdocs build --strict --site-dir /tmp/crpc-go-site
python3 docs/tools/check-docs.py . /tmp/crpc-go-site /tmp/crpc-node-site
```

The checker verifies inventory fields/unique IDs/source paths/example-reference
paths/reference anchors, local assets and links, and paired-site cross-links.
External links are listed separately: existence of a link does not prove remote
availability. Prior-document mentions are an exact-text discovery signal, not
proof of accurate historical coverage. A generated reference row is not an
executable test of every API or third-party TypeBox constructor.

The source census is pinned to the release-candidate metadata commit (containing the independently verified scaffolder safety fix)
and rejects tracked implementation changes. Public signatures remain v2-compatible;
scaffolder refusal behavior is corrected. Source links name that review commit,
which must be pushed before public documentation deployment. Updating that baseline requires a source/default review;
do not label a new API inventory as the old published revision.

Keep the handwritten task guides concise. Use snippets from docs/examples for
complete programs and focused compile tests for fragments. Review changed public
options/defaults against implementation before refreshing tables. A successful
strict build does not prove Mermaid execution or mobile/search behavior: those
need browser checks. Read the contributor testing guide for runtime tests.
