# Convert CSV action

The SOP source is the [system-response workbook template](https://github.com/USACE-Cloud-Compute/ffrd-templates/blob/main/docs/ffrd-templates/Data%20Delivery%20Templates/system-response.xlsx).
The supplied `system-response.xlsx` was inspected locally: its `SystemResponse`
sheet contains three curves in the paired-column layout described below.

`convert-csv` reads a UTF-8 CSV export, with or without a byte-order mark, and
writes a JSON fragility model for `single-sample` or `all-samples`. Save the
spreadsheet as CSV first; XLSX workbooks are not accepted directly. In Excel,
select the `SystemResponse` sheet, then save that sheet as UTF-8 CSV. Provide
that CSV to the action. Review the export before running: spreadsheet formatting
can change identifiers or numeric precision.

Each curve occupies two adjacent columns. Metadata rows contain a field name and
value, followed by a `stage,probability` row and numeric point rows. Supported
metadata labels are `hydraulic model unit`, `2d connection name`, `Breach FID`,
`NLD System id`, `NLD System Name`, `NLD Segment id`, `NIDID`, `NID Dam Name`,
`failure mode`, `source`, `Top Elev`, and `Toe Elev` (case insensitive). A
location name and at least two points are required for each curve. Stages must
increase and probabilities must be nondecreasing and between zero and one.
Curves remain in column order. CSV quoting preserves commas in metadata values.
The synthetic [complete single-curve example](../testdata/NLD_fakelevee_fragilitycurve.csv)
shows every supported metadata field, including a quoted comma.

The input data source must be named `curves` with a `default` path. Exactly one
output data source with a `default` path is required. No action attributes are
used. The JSON model name is `fragility-curves`; each stage becomes an `xvalues`
entry and each probability becomes a `DeterministicDistribution` in
`ydistributions`. No intermediate files are created.

```json
{
  "name": "convert-csv",
  "type": "convert-csv",
  "inputs": [{"name": "curves", "store_name": "local", "paths": {"default": "curves.csv"}}],
  "outputs": [{"name": "model", "store_name": "local", "paths": {"default": "model.json"}}]
}
```

This action rejects malformed CSV, unknown metadata, incomplete point pairs,
invalid numeric values and missing required data before writing the output.

## Combine multiple CSV files

`combine-csv` accepts one or more named input data sources, each with a `default`
path, and exactly one output with a `default` path. Each input may contain one
or more paired-column curves. The JSON model preserves the order of input data
sources and then the column order within each source. Use this action when, for
example, an exported multi-curve file and separately supplied dam curves must
be combined into one model. List each source explicitly; directories are not
scanned. It has no action attributes and uses the same validation as `convert-csv`.
