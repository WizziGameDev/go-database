package go_database

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"time"
)

func GetConnection() *sql.DB {
	fmt.Println("TestDBConnection")

	db, err := sql.Open("mysql", "root:12345@tcp(127.0.0.1:3306)/golang-database?parseTime=true")

	if err != nil {
		panic(err)
	}

	db.SetMaxIdleConns(10)                  // koneksi idle ya siap/sedia
	db.SetMaxOpenConns(100)                 // koneksi maksimal, jika request >100 maka akan menunggu
	db.SetConnMaxIdleTime(5 * time.Minute)  // koneksi yang lebih dari idle/minimal akan bertahan selama 5 menit (kondisi gak digunakan)
	db.SetConnMaxLifetime(30 * time.Minute) // Setelah waktu tertentu akan melakukan new connection/relog

	return db
}
