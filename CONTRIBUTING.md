# Contributing

This repository is a Cloud Compute plugin. Consult the proposed central
[contribution process](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/CONTRIBUTING.md),
[standards](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/standards.md),
and [styles](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/styles.md).
The local review used draft revision `cc50e8b`; adoption has not been established.

Discuss contract changes in an issue and branch from the current default branch.
Run `go test -mod=readonly -count=1 -shuffle=on ./...` and `go vet ./...` in an
environment with the pinned Go dependencies; the default build uses `CGO_ENABLED=0`.
Test fixtures are under `internal/testdata`; tests must not modify them.
For behavioral changes, include reproducible inputs and expected results. Update
the changelog and document payload and registered-image compatibility in the PR.
Changes to Dockerfiles, workflows, credentials, or wire contracts need the
additional review described by the proposed central process.
