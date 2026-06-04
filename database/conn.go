package database

import (
	"database/sql"
	"fmt"
	"os"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var (
	db   *sql.DB
	once sync.Once
)

func GetDB() (*sql.DB, error) {
	var err error
	once.Do(func() {
		user := os.Getenv("USER_DATABASE")
		password := os.Getenv("PASSWORD_DATABASE")
		host := os.Getenv("HOST_DATABASE")
		port := os.Getenv("PORT_DATABASE")
		name := os.Getenv("NAME_DATABASE")

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, name)

		db, err = sql.Open("mysql", dsn)
		if err != nil {
			return
		}

		db.SetConnMaxLifetime(3 * time.Minute)
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(10)
	})
	return db, err
}
