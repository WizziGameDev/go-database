package go_database

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"testing"
)

/*
	Wajib melakukan close agar tidak perlu kill lewat db
	"username:password@tcp(127.0.0.1:port(default 3306)/name_database"
*/

func TestDBConnection(t *testing.T) {
	fmt.Println("TestDBConnection")

	db, err := sql.Open("mysql", "root:12345@tcp(127.0.0.1:3306)/golang-database")

	if err != nil {
		panic(err)
	}

	defer db.Close()

}
