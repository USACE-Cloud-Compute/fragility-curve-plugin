# Fragility curve regression tests

Run from the repository root in Bash with Go 1.27.5 and Docker.

```bash
export CGO_ENABLED=0
go test -mod=readonly -count=1 -shuffle=on ./...
go vet ./...
docker build -f Dockerfile.prod -t fragility-curve-plugin:ci .
FRAGILITY_TEST_IMAGE=fragility-curve-plugin:ci go test -mod=readonly -count=1 -v -run '^TestExamples$' .
```

Each pass starts with a fresh copy of the [inputs](../examples/inputs) and
payloads. Native runs substitute the temporary root for `/model`. Docker uses
the example environment file, a read-only model mount, a writable temporary
output directory and no network. The image runs as its default user.
Separate cases require exit code 1, the expected error log and an empty
output directory for missing north.csv and malformed payload JSON.

## Baseline review

The [14 outputs](golden) came from source `c3ee85c` on Windows amd64 with
Go 1.27.5, CGO disabled, cc-go-sdk `7fa12ab571fd` and go-statistics
`029bb81f1048`. Full module versions are in [go.mod](../go.mod).
The native build used `go build -mod=readonly -o "$env:TEMP\frag-check.exe" .`
in PowerShell with `GOFLAGS=-buildvcs=false`. To reproduce, copy examples
to a fresh directory, replace /model in each copied payload with that
directory using forward slashes, and run from PowerShell with $root set
to the same absolute path.

```powershell
$env:CC_STORE_TYPE = 'FS'
$env:CC_FSB_ROOT_PATH = $root
$env:CC_EVENT_IDENTIFIER = '1'
foreach ($action in 'convert-csv','combine-csv','single-sample','all-samples') {
    $env:CC_PAYLOAD_ID = $action
    & "$env:TEMP\frag-check.exe"
    if ($LASTEXITCODE) { throw "$action failed" }
}
```

Review the temporary output against the stored files before accepting changes.
North spans 10–12 and south spans 20–22, both linear in probability.
For each block seed 201 through 210, the first two Go math/rand draws
give elevations 10 + 2u and 20 + 2v in that order. The first event must
match the single sample. The deterministic curves do not exercise variation
from the realization seed.

Absolute tolerance is zero for these fixed seeds and simple linear curves
with the pinned implementation. Comparisons preserve number spelling, keys,
location order and event order, ignoring JSON whitespace and CSV line-ending
differences. Tests never write to the baselines.
