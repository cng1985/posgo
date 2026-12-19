package database

import (
	common "git.nbsaas.com/cng1985/go-common/config"
	driver "git.nbsaas.com/cng1985/go-common/database"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

func Open(cfg common.DatabaseConfig) (*gorm.DB, error) {
	db, err := driver.Open(&common.Config{Database: cfg})
	if err != nil {
		return nil, err
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	db.NowFunc = func() time.Time { return time.Now().UTC() }
	return db, nil
}
