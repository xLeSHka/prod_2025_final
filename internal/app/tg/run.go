package tg

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/botkit"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"golang.org/x/net/context"
)

func Run(bot *botkit.Bot, lc fx.Lifecycle) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				err := bot.Run()
				if err != nil {
					bot.Log.Error("failed to start bot", zap.Error(err))
				}
			}()
			bot.Log.Info("started bot")
			return nil
		},
		OnStop: nil,
	})
}
