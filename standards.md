# Fragility Curve Plugin standards

This is a Plugin-class repository. The [Cloud Compute standards](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/standards.md)
are proposed, not established as adopted here. The local draft reviewed was
`cc50e8b42d71006ea007dd654b90ad21ae609ce7`.

| Review area | Evidence and outstanding work |
| --- | --- |
| Action documentation (STD-DOC-001–002) | The [local quick start](README.md#run-locally-without-credentials) covers all four registered actions with [filesystem examples](examples/). |
| Wire compatibility (STD-WIRE-001–005, 022) | Compare payloads with the pinned Go SDK and central JSON schemas before changing keys or paths. |
| Reproducibility and tests (STD-LANG-004–005, STD-TST-004–006) | [Regression tests](testdata/README.md) cover repeat runs, fixed outputs, missing input and malformed payloads. Verify the production image in CI. Additional failure cases remain open. |
| Runtime (STD-PLG-030–036) | Verify the scratch image, container command, certificates, writable paths and resource sizing. |
| Review and release (STD-REV-001–008, STD-OPS-001) | See [CONTRIBUTING.md](CONTRIBUTING.md); verify hosted checks and repository rules before recommending enforcement. |

This is a review guide, not a claim of conformance.
