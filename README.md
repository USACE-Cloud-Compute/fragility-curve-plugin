# Fragility Curve Plugin

Repository class: **Plugin**.
A fragility curve plugin for cloud wat.

## Actions

- [`convert-csv`](internal/actions/convert-csv.md) converts a CSV exported from
  the paired-column fragility curve spreadsheet into the JSON model consumed by
  the sampling actions. It does not read `.xlsx` files directly.
- [`combine-csv`](internal/actions/convert-csv.md#combine-multiple-csv-files)
  combines curves from several CSV inputs into one model.
- [`single-sample`](internal/actions/single-sample.md) samples one event.
- [`all-samples`](internal/actions/all-samples.md) samples an array of events.

Conversion must run before sampling when the input is CSV. Existing JSON models
can be supplied directly to the sampling actions. See [contributing](CONTRIBUTING.md)
and the [standards review guide](standards.md). The plugin uses the Go SDK pinned
in `go.mod`. `Dockerfile.dev` provides a development environment and
`Dockerfile.prod` builds a CGO-disabled executable into a scratch image:

```sh
docker build -f Dockerfile.prod -t fragility-curve-plugin:local .
```

The image runs as UID 65532; mounted output directories must be writable by that
user. It includes CA certificates for HTTPS access. The main executable does not
register a TileDB store. The array-store options require a registered SDK store
implementing the metadata and multidimensional-array interfaces.
The repository is MIT licensed. Startup logs are JSON; `CC_LOGGING_LEVEL` accepts
Go slog levels such as `DEBUG`, `INFO`, `WARN`, and `ERROR` (default `INFO`).

## Run locally without credentials

Build the image above from the repository root. The build downloads dependencies.
The examples run offline with Docker in Linux container mode. From the repository
root, run these commands in PowerShell or Bash. On Linux, if UID 65532 cannot
write to `examples/output`, add `--user "$(id -u):$(id -g)"` after `docker run`
in Bash to run as your host user.

```sh
cd examples
docker run --rm --network none --env-file .env-mnt -v "${PWD}:/model" fragility-curve-plugin:local
docker run --rm --network none --env-file .env-mnt -e CC_PAYLOAD_ID=combine-csv -v "${PWD}:/model" fragility-curve-plugin:local
docker run --rm --network none --env-file .env-mnt -e CC_PAYLOAD_ID=single-sample -v "${PWD}:/model" fragility-curve-plugin:local
docker run --rm --network none --env-file .env-mnt -e CC_PAYLOAD_ID=all-samples -v "${PWD}:/model" fragility-curve-plugin:local
```

[.env-mnt](examples/.env-mnt) selects the filesystem store (`CC_STORE_TYPE=FS`)
and sets `CC_FSB_ROOT_PATH=/model`. The SDK loads `/model/<CC_PAYLOAD_ID>/payload`.
Each payload also uses `/model` as its local data root. `CC_EVENT_IDENTIFIER=1`
identifies the run. Batch filenames use the one-based position in the seed array.

| Payload | Synthetic inputs | Files in `examples/output/` |
| --- | --- | --- |
| [convert-csv](examples/convert-csv/payload) (default) | North curve | `north.json` |
| [combine-csv](examples/combine-csv/payload) | North and south CSVs, in that order | `combined.json` |
| [single-sample](examples/single-sample/payload) | Combined model and `inputs/event.json` | `single.json` |
| [all-samples](examples/all-samples/payload) | Combined model and `inputs/events.json` | `elevations.csv` and `event-1.json` through `event-10.json` |

Run `combine-csv` before either sampling example. The two conversion examples
are independent. Rerunning an example replaces its ignored output files.
Check that `single.json` matches `event-1.json` and that the CSV contains ten
data rows under `event_number,north,south`. The first row should be
`1,10.288131879119783,21.62557737399771`.

Both samplers use `fragilitycurveplugin.block_seed` for natural variability
and `realization_seed` for knowledge uncertainty. They ignore `event_seed`.
The first event uses the same seeds in both examples. For batches of ten events
or fewer, `all-samples` logs progress after writing each event file.

## Regression tests

Run `go test -mod=readonly -count=1 -shuffle=on ./...` and `go vet ./...` from
the repository root. The suite runs all four examples twice in temporary
directories and checks the results against [stored outputs](testdata/golden).
See the [test guide](testdata/README.md) for Docker commands and baseline review.

## Example Fragility Curve
The table below gives an example of a fragility curve, the x values are probability and the y values are elevation. The elevation is represented as a distribution for a given probability of failure of the infrastructure being modeled. The elevation is expressed as a distributed variable to represent the uncertainty in the predicted elevation of failure for any given probability.

![Image of Example Fragility Curve](example_fragility_curve.png)

|Probability|Min Elevation|Most Likely Elevation|Max Elevation|Distribution Type|
|---|---|---|---|---|
|0.0|98|99|100|Triangular|
|0.1|99|100|101|Triangular|
|0.2|100|101|102|Triangular|
|0.3|101|102|103|Triangular|
|0.4|102|103|104|Triangular|
|0.5|103|104|105|Triangular|
|0.6|104|105|106|Triangular|
|0.7|105|106|107|Triangular|
|0.8|106|107|108|Triangular|
|0.9|107|108|109|Triangular|
|1.0|108|109|110|Triangular|

That same table is represented in this example json data file
```json
{
    "name":"testModel",
	"locations": [{
		"location": "levee1",
		"probability-stage": {
			"xvalues": [0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1],
			"ydistributions": [{
				"type": "TriangularDistribution",
				"parameters": {
					"min": 98,
					"mostlikely": 99,
					"max": 100
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 99,
					"mostlikely": 100,
					"max": 101
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 100,
					"mostlikely": 101,
					"max": 102
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 101,
					"mostlikely": 102,
					"max": 103
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 102,
					"mostlikely": 103,
					"max": 104
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 103,
					"mostlikely": 104,
					"max": 105
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 104,
					"mostlikely": 105,
					"max": 106
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 105,
					"mostlikely": 106,
					"max": 107
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 106,
					"mostlikely": 107,
					"max": 108
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 107,
					"mostlikely": 108,
					"max": 109
				}
			}, {
				"type": "TriangularDistribution",
				"parameters": {
					"min": 108,
					"mostlikely": 109,
					"max": 110
				}
			}]
		}
	}]
}
```
