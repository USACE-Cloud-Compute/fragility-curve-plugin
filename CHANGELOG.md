# Changelog

## Unreleased

- Add contributor and standards review guidance.
- Add `convert-csv` and `combine-csv` to create fragility model JSON from paired-column CSV exports.
- Replace host-specific conversion scripts in tests with isolated parser and sampling tests.
- Emit structured startup and failure logs and return a nonzero exit status on action errors.
- Build a CGO-disabled executable in Ubuntu and run it in a non-root scratch image; use SDK store-interface terminology for array operations.
