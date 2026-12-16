package actions

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/usace-cloud-compute/cc-go-sdk"
	"github.com/usace-cloud-compute/fragility-curves/internal/compute"
)

const (
	allSamplesActionName string = "all-samples"
)

func init() {
	cc.ActionRegistry.RegisterAction(allSamplesActionName, &AllSamplesAction{})
}

type AllSamplesAction struct {
	cc.ActionRunnerBase
}

func (asa *AllSamplesAction) Run() error {
	a := asa.Action
	readSeedsFromArrayStore := a.Attributes.GetBooleanOrDefault("seeds_format", false)
	writeSamplesToArrayStore := a.Attributes.GetBooleanOrDefault("elevations_format", false)
	if len(a.Outputs) != 1 {
		err := errors.New("more than one output was defined")
		asa.Log("fatal error", "error", err)
		return err
	}

	var fcm compute.Model
	modelReader, err := a.GetReader(cc.DataSourceOpInput{DataSourceName: "fragilitycurve", PathKey: "default"})
	if err != nil {
		asa.Log("failed to get data source reader", "datasource", "fragilitycurve", "pathkey", "default", "error", err)
		return err
	}
	defer modelReader.Close()
	err = json.NewDecoder(modelReader).Decode(&fcm)
	if err != nil {
		asa.Log("failed to decode json fragility curves", "error", err)
		return err
	}
	//seeds
	seeds := make([]compute.SeedSet, 0)
	if readSeedsFromArrayStore {
		seeds, err = compute.ReadSeedsFromArrayStore(a.IOManager, "store", "seeds", "fragilitycurveplugin") //improve this to not be hard coded.
		if err != nil {
			asa.Log("failed to read seeds from array store", "error", err)
			return err
		}
	} else {
		//json
		eventConfigurationReader, err := a.GetReader(cc.DataSourceOpInput{DataSourceName: "seeds", PathKey: "default"})
		if err != nil {
			asa.Log("failed to read seeds from json", "error", err)
			return err
		}
		var ecs []compute.EventConfiguration
		defer eventConfigurationReader.Close()
		err = json.NewDecoder(eventConfigurationReader).Decode(&ecs)
		if err != nil {
			asa.Log("failed to decode seeds json", "error", err)
			return err
		}
		for _, ec := range ecs {
			seeds = append(seeds, ec.Seeds["fragilitycurveplugin"])
		}
	}

	modelResult, err := fcm.ComputeAll(seeds)
	if err != nil {
		asa.Log("failed to perform computeAll", "error", err)
		return err
	}
	if writeSamplesToArrayStore {
		err = compute.WriteFailureElevationsToArrayStore(a.IOManager, "store", "failure_elevations", modelResult)
		if err != nil {
			asa.Log("failed to write failure elevations to array store", "error", err)
			return err
		}
	} else {
		strdatab := strings.Builder{}
		for i, r := range modelResult {
			istring := fmt.Sprintf("%v", i+1)
			if i == 0 {
				strdatab.WriteString("event_number")
				for _, elev := range r.Results {
					strdatab.WriteString(fmt.Sprintf(",%s", elev.Name))
				}
				strdatab.WriteString("\n")
			}
			strdatab.WriteString(istring)
			for _, elev := range r.Results {
				strdatab.WriteString(fmt.Sprintf(",%v", elev.FailureElevation))
			}
			strdatab.WriteString("\n")

			data, err := json.Marshal(r)
			if err != nil {
				asa.Log("failed to marshall event json", "error", err)
				return err
			}

			input := cc.PutOpInput{
				SrcReader: bytes.NewReader(data),
				DataSourceOpInput: cc.DataSourceOpInput{
					DataSourceName: a.Outputs[0].Name,
					PathKey:        "event",
					TemplateVars: map[string]string{
						"eventnumber": istring,
					},
				},
			}
			_, err = a.Put(input)
			if err != nil {
				asa.Log("failed to copy output", "datasource", a.Outputs[0].Name, "pathkey", "event", "error", err)
				return err
			}
			if percent, report := eventProgress(i+1, len(modelResult)); report {
				asa.Log("Progress", "percent", percent)
			}
		}
		data := []byte(strdatab.String())
		input := cc.PutOpInput{
			SrcReader:         bytes.NewReader(data),
			DataSourceOpInput: cc.DataSourceOpInput{DataSourceName: a.Outputs[0].Name, PathKey: "default"},
		}
		_, err = a.Put(input)
		if err != nil {
			asa.Log("failed to copy output", "datasource", a.Outputs[0].Name, "pathkey", "default", "error", err)
			return err
		}
	}
	return nil
}

// Report each event for small batches and each crossed 10% threshold otherwise.
func eventProgress(written, total int) (int, bool) {
	if total == 0 || written == 0 {
		return 0, false
	}
	return written * 100 / total, written*10/total != (written-1)*10/total
}
