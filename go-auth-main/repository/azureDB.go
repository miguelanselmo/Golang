package repository

import (
	"jwt-auth/models"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

const dsn = "sqlserver://azuredbuser:azureuserdb9.@azuredbservermiguelanselmo.database.windows.net:1433?database=AzureDatabaseSQL"

var DB *gorm.DB

func Connect() {
	connection, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("could not connect to the database")
	}

	DB = connection

	connection.AutoMigrate(&models.User{})
}
