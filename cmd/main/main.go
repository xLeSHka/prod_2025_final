package main

import (
	"github.com/xLeSHka/prod_2025_final/app"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func main() {
	mainLogger, err := logger.New()
	if err != nil {
		println("main: failed create logger, error: ", err)
		return
	}
	defer mainLogger.Sync()

	fx.New(app.App, fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
		defer log.Sync()
		return &fxevent.ZapLogger{Logger: log}
	})).Run()

}
