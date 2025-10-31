package tg

import (
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/botkit"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/botkit/botapi"
	"github.com/xLeSHka/prod_2025_final/internal/app/tg/handler"
	"go.uber.org/fx"
)

var TGHandlers = fx.Module("tgHandlers",
	fx.Provide(
		botapi.New,
		handler.New,
		botkit.New,
	),
	fx.Invoke(
		Run,
	),
)
