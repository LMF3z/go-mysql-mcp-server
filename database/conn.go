package database

import (
	"database/sql"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func NewMySQLConnection() (*sql.DB, error) {
	var dsn = os.Getenv("USER_DATABASE") + ":" + os.Getenv("PASSWORD_DATABASE") + "@tcp(" + os.Getenv("HOST_DATABASE") + ":" + os.Getenv("PORT_DATABASE") + ")/" + os.Getenv("NAME_DATABASE") + "?parseTime=true"

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		panic(err)
	}
	// See "Important settings" section.
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	return db, err
}
