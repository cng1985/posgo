package dashboard

import "go.uber.org/fx"

var Module = fx.Module("dashboard", fx.Provide(NewRepository, NewResource, NewController), fx.Invoke((*Controller).Register))
