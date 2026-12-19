package database

import (
	"context"
	"examgo/internal/platform/config"
	cc "git.nbsaas.com/cng1985/go-common/config"
	common "git.nbsaas.com/cng1985/go-common/database"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(c config.Config) (*gorm.DB, error) {
	db, e := common.Open(&cc.Config{Database: c.Database})
	if e != nil {
		return nil, e
	}
	db.Logger = logger.Discard
	return db, nil
}
func Provide(l fx.Lifecycle, c config.Config) (*gorm.DB, error) {
	db, e := Open(c)
	if e != nil {
		return nil, e
	}
	pool, e := db.DB()
	if e != nil {
		return nil, e
	}
	l.Append(fx.Hook{OnStop: func(context.Context) error { return pool.Close() }})
	return db, nil
}
