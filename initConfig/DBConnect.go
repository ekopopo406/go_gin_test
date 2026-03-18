package initconfig

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetDBConnectWithLogger(dbparam string, gormLogger logger.Interface) *gorm.DB {

	db, err := gorm.Open(mysql.Open(dbparam), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		fmt.Println(err)
		panic("failed to connect database")
	}

	return db
}

func GetDBConnect(dsn string) *gorm.DB {
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	return db
}
