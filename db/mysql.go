package db

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var Conn *sql.DB

func InitDB() {
	var err error
	Conn, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/gallery_app")
	if err != nil {
		log.Fatal("DB Error:", err)
	}

	if err = Conn.Ping(); err != nil {
		log.Fatal("DB Ping Error:", err)
	}
}
