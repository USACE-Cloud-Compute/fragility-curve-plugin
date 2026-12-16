package compute

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/HydrologicEngineeringCenter/go-statistics/paireddata"
	"github.com/HydrologicEngineeringCenter/go-statistics/statistics"
)

// ParseCSV accepts metadata and stage/probability pairs in adjacent columns.
func ParseCSV(input io.Reader, name string) (Model, error) {
	r := csv.NewReader(input)
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return Model{}, fmt.Errorf("read CSV: %w", err)
	}
	if len(records) == 0 {
		return Model{}, fmt.Errorf("empty CSV")
	}
	if len(records[0]) > 0 {
		records[0][0] = strings.TrimPrefix(records[0][0], "\ufeff")
	}
	width := 0
	for _, row := range records {
		if len(row) > width {
			width = len(row)
		}
	}
	if width%2 != 0 {
		return Model{}, fmt.Errorf("CSV must contain pairs of columns")
	}
	result := Model{Name: name, Locations: make([]FragilityCurveLocation, 0, width/2)}
	for col := 0; col < width; col += 2 {
		loc := FragilityCurveLocation{FragilityCurve: paireddata.UncertaintyPairedData{Xvals: []float64{}, Yvals: []statistics.ContinuousDistribution{}}}
		var previousProbability float64
		foundHeader := false
		for i, row := range records {
			field := func(n int) string {
				if n >= len(row) {
					return ""
				}
				return strings.TrimSpace(row[n])
			}
			key, value := field(col), field(col+1)
			if !foundHeader {
				switch strings.ToLower(key) {
				case "hydraulic model unit":
					loc.Hydraulic_Model_Unit = value
				case "2d connection name":
					loc.Name = value
				case "breach fid":
					loc.Breach_FID = value
				case "nld system id":
					loc.NLD_System_ID = value
				case "nld system name":
					loc.NLD_System_Name = value
				case "nld segment id":
					loc.NLD_Segment_ID = value
				case "nidid":
					loc.NIDID = value
				case "nid dam name":
					loc.NID_Dam_Name = value
				case "failure mode":
					loc.FailureMode = value
				case "source":
					loc.Source = value
				case "top elev":
					loc.Top_Elev = value
				case "toe elev":
					loc.Toe_Elev = value
				case "stage":
					if !strings.EqualFold(value, "probability") {
						return Model{}, fmt.Errorf("curve %d row %d: expected probability header", col/2+1, i+1)
					}
					foundHeader = true
				case "":
				default:
					return Model{}, fmt.Errorf("curve %d row %d: unknown metadata %q", col/2+1, i+1, key)
				}
				continue
			}
			if key == "" && value == "" {
				continue
			}
			stage, e1 := strconv.ParseFloat(key, 64)
			probability, e2 := strconv.ParseFloat(value, 64)
			if e1 != nil || e2 != nil || math.IsNaN(stage) || math.IsInf(stage, 0) || math.IsNaN(probability) || math.IsInf(probability, 0) || probability < 0 || probability > 1 {
				return Model{}, fmt.Errorf("curve %d row %d: invalid stage or probability", col/2+1, i+1)
			}
			if len(loc.FragilityCurve.Xvals) > 0 && stage <= loc.FragilityCurve.Xvals[len(loc.FragilityCurve.Xvals)-1] {
				return Model{}, fmt.Errorf("curve %d row %d: stages must increase", col/2+1, i+1)
			}
			if len(loc.FragilityCurve.Yvals) > 0 && probability < previousProbability {
				return Model{}, fmt.Errorf("curve %d row %d: probabilities must not decrease", col/2+1, i+1)
			}
			loc.FragilityCurve.Xvals = append(loc.FragilityCurve.Xvals, stage)
			loc.FragilityCurve.Yvals = append(loc.FragilityCurve.Yvals, statistics.DeterministicDistribution{Value: probability})
			previousProbability = probability
		}
		if !foundHeader || loc.Name == "" || len(loc.FragilityCurve.Xvals) < 2 {
			return Model{}, fmt.Errorf("curve %d: location, stage header and at least two points required", col/2+1)
		}
		result.Locations = append(result.Locations, loc)
	}
	return result, nil
}
