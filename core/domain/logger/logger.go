package logger

import (
	"go.uber.org/zap"
)

// Exposed for use on global levels
var Log *zap.SugaredLogger

func Init(mode string) {
	var core *zap.Logger
	var err error

	if mode == "dev" {
		core, err = zap.NewDevelopment()
	} else {
		core, err = zap.NewProduction()
	}
	if err != nil {
		panic(err)
	}
	Log = core.Sugar()
}

func Get() *zap.SugaredLogger {
	return Log
}
