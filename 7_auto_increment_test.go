package go_database

import (
	"context"
	"fmt"
	"testing"
)

/*
	Mengambil value dari auto increment id dengan LastInsertId -> int64
*/

func TestLastInsertID(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	email, comment := "budi@gmail.com", "Hello Bro"

	query := "INSERT INTO comments (email, comment) VALUES (?, ?)"
	result, err := db.ExecContext(ctx, query, email, comment)
	if err != nil {
		panic(err)
	}

	id, err := result.LastInsertId() // ambil last insert id
	if err != nil {
		panic(err)
	}

	fmt.Println("Last Insert ID Successfully get with ID: ", id)
}
