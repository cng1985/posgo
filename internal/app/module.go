package app

import (
	"github.com/cng1985/posgo/internal/modules/checkout"
	"github.com/cng1985/posgo/internal/modules/dashboard"
	"github.com/cng1985/posgo/internal/modules/identity"
	"github.com/cng1985/posgo/internal/modules/member"
	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/product"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/server"
	"github.com/cng1985/posgo/web"
	webadmin "github.com/cng1985/posgo/web-admin"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

var business = fx.Options(identity.Module, member.Module, product.Module, promotion.Module, payment.Module, checkout.Module, dashboard.Module)
var Module = fx.Options(fx.Provide(provideStore, server.Engine, func(s *shared.Store) *gorm.DB { return s.DB }), business, web.Module, webadmin.Module, fx.Invoke(server.Start))
