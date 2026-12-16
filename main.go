package main

import (
	"log/slog"
	"os"

	"github.com/usace-cloud-compute/cc-go-sdk"
	_ "github.com/usace-cloud-compute/fragility-curves/internal/actions"
)

var commit string
var date string
var version = "dev"

func main() {
	var level slog.Level
	if err := level.UnmarshalText([]byte(os.Getenv("CC_LOGGING_LEVEL"))); err != nil {
		level = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})).With("plugin", "fragility-curve-plugin"))
	slog.Info("starting plugin", "version", version, "build", commit, "date", date)
	pm, err := cc.InitPluginManager()
	if err != nil {
		slog.Error("unable to initialize plugin manager", "exit_code", 1)
		os.Exit(1)
	}

	pm.Logger.Info("Fragility Curves", "version", commit, "build-date", date)

	err = pm.RunActions()
	if err != nil {
		slog.Error("action failed", "exit_code", 1)
		os.Exit(1)
	}
	slog.Info("finished")

}
