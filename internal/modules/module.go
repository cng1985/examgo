package modules

import (
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"examgo/internal/modules/portal"
	"go.uber.org/fx"
)

var Module = fx.Module("business", account.Module, bank.Module, exam.Module, portal.Module)
