package logger

import "go.uber.org/zap"

// Log is a global zap logger (exported)
var Log *zap.Logger

func Init() {
	var err error
	Log, err = zap.NewProduction()
	if err != nil {
		panic(err)
	}
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
