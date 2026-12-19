package identity

import "go.uber.org/fx"

var Module = fx.Module("identity", fx.Provide(Routes, NewRepository, NewResource, NewController), fx.Invoke((*Controller).Register))
