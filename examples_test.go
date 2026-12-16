package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

var exampleActions = []string{"convert-csv", "combine-csv", "single-sample", "all-samples"}

func TestExamples(t *testing.T) {
	if os.Getenv("FRAGILITY_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	image := os.Getenv("FRAGILITY_TEST_IMAGE")
	for _, name := range []string{"first", "repeat", "missing-input", "malformed-payload"} {
		t.Run(name, func(t *testing.T) {
			root := exampleRoot(t, image)
			output := filepath.Join(root, "output")
			switch name {
			case "missing-input":
				if err := os.Remove(filepath.Join(root, "inputs", "north.csv")); err != nil {
					t.Fatal(err)
				}
				runExample(t, image, root, "convert-csv", "action failed")
			case "malformed-payload":
				if err := os.WriteFile(filepath.Join(root, "convert-csv", "payload"), []byte("{"), 0644); err != nil {
					t.Fatal(err)
				}
				runExample(t, image, root, "convert-csv", "unable to initialize plugin manager")
			default:
				for _, action := range exampleActions {
					runExample(t, image, root, action, "")
				}
				compareExamples(t, output)
				return
			}
			files, err := os.ReadDir(output)
			if err != nil || len(files) != 0 {
				t.Fatalf("expected empty output, got %v, error %v", files, err)
			}
		})
	}
}

func exampleRoot(t *testing.T, image string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "inputs"), os.DirFS("examples/inputs")); err != nil {
		t.Fatal(err)
	}
	for _, action := range exampleActions {
		dir := filepath.Join(root, action)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		data := exampleFile(t, "examples", action, "payload")
		if image == "" {
			path, err := json.Marshal(filepath.ToSlash(root))
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.ReplaceAll(data, []byte(`"/model"`), path)
		}
		if err := os.WriteFile(filepath.Join(dir, "payload"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// The scratch image runs as UID 65532. Only this disposable output is writable.
	output := filepath.Join(root, "output")
	if err := os.Mkdir(output, 0755); err != nil {
		t.Fatal(err)
	}
	if image != "" {
		if err := os.Chmod(root, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(output, 0777); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func runExample(t *testing.T, image, root, action, failure string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	if image != "" {
		cmd = exec.CommandContext(ctx, "docker", "run", "--rm", "--network", "none", "--env-file", "examples/.env-mnt", "-e", "CC_PAYLOAD_ID="+action, "-v", root+":/model:ro", "-v", filepath.Join(root, "output")+":/model/output", image)
	} else {
		cmd = exec.CommandContext(ctx, os.Args[0], "-test.run=^TestExamples$")
		cmd.Env = append(os.Environ(), "FRAGILITY_CHILD=1", "CC_STORE_TYPE=FS", "CC_FSB_ROOT_PATH="+filepath.ToSlash(root), "CC_EVENT_IDENTIFIER=1", "CC_LOGGING_LEVEL=INFO", "CC_PAYLOAD_ID="+action)
	}
	log, err := cmd.CombinedOutput()
	if failure != "" {
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || !bytes.Contains(log, []byte(`"msg":"`+failure+`"`)) {
			t.Fatalf("%s expected exit 1 and %q, got %v\n%s", action, failure, err, log)
		}
	} else if err != nil {
		t.Fatalf("%s: %v\n%s", action, err, log)
	}
}

func exampleFile(t *testing.T, parts ...string) []byte {
	t.Helper()
	path := filepath.Join(parts...)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) == ".json" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, data); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return compact.Bytes()
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func compareExamples(t *testing.T, output string) {
	t.Helper()
	golden := "testdata/golden"
	expected, err := os.ReadDir(golden)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadDir(output)
	if err != nil {
		t.Fatal(err)
	}
	if len(expected) != 14 || len(actual) != len(expected) {
		t.Fatalf("expected 14 files, golden %v, actual %v", expected, actual)
	}
	for _, entry := range expected {
		name := entry.Name()
		want := exampleFile(t, golden, name)
		got := exampleFile(t, output, name)
		if !bytes.Equal(got, want) {
			t.Errorf("%s mismatch\nwant %s\ngot %s", name, want, got)
		}
	}
	if !bytes.Equal(exampleFile(t, output, "single.json"), exampleFile(t, output, "event-1.json")) {
		t.Error("single sample differs from batch event 1")
	}
}
