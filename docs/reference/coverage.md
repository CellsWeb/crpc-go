# API documentation coverage

[Download API inventory](api-inventory.json) · [Coverage data](coverage.json) ·
[How the inventory is generated](../tools/README.md)

Every inventoried public symbol, parameter or field has a source link and a
reference anchor. The inventory distinguishes framework exports, CLI implementation
exports and external schema dependency APIs. Platform-inherited members and private
implementation modules have justified exclusions in the JSON.

Use the task guides to learn a workflow; use generated references to find exact
names and signatures. Runtime-default overrides are reviewed separately from
language declaration defaults. Source and regression-test links support review;
they do not claim every possible configuration was executed.

## Known declaration and behavior limits

- SchemaRule.Pattern is not enforced by Validate or emitted by ToJSONSchema.
  WithDefault stores metadata but does not fill missing input.
- Middleware header/options schemas describe documentation, not automatic checks.
- Generated PORT/HOST/RPC_PATH examples are not read by generated main;
  programmatic Config values still control those fields. No dotenv loader is implied.
- ModeS3 is declared, but the storage implementation is local-only; image helpers
  persist files and do not promise image resizing.

These are documented source behaviors, not silently repaired runtime changes.

## Scaffolder source revision

The census follows the independently verified safety commit rather than the older
published v2.0.0 writer. Public signatures are unchanged; refusal semantics are
corrected. Private writer helpers are implementation details, not new public APIs.
See [release availability](../cli.md#release-availability).
