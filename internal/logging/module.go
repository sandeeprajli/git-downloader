package logging

import (
	"go.uber.org/fx"
)

// Provide -
var Provide = fx.Options(
	fx.Logger(CreatePrinter(CreateLogger())),
	fx.Provide(CreateLogger),
)

// ProvideLocal -
var ProvideLocal = fx.Options(
	fx.Logger(CreatePrinter(CreateDevelopmentLogger())),
	fx.Provide(CreateDevelopmentLogger),
)
