package database

import (
	"fira.itohgero.com/database/server"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

var DB *gorm.DB

func Connect() {
	if os.Getenv("DB_TYPE") == "mysql" {
		dsn := server.DsnMysql()
		connection, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("failed enpoint connect mysql database")
		}
		DB = connection
		err = Migration(connection)
		if err != nil {
			return
		}
	}

	if os.Getenv("DB_TYPE") == "postgres" {
		dsn := server.DsnPostgres()
		connection, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("failed endpoint connect postgres database")
		}
		DB = connection
		err = Migration(connection)
		if err != nil {
			return
		}
	}
}
