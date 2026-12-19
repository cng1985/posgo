package promotion

import "go.uber.org/fx"

var Module = fx.Module("promotion", fx.Provide(NewRepository, NewResource, NewController), fx.Invoke((*Controller).Register))
