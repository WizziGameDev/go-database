package go_database

import (
	"context"
	"fmt"
	"testing"
)

func TestQuerySQL(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()

	rows, err := db.QueryContext(ctx, "SELECT id, name FROM customer")
	if err != nil {
		panic(err)
	}

	// wajib di close rows nya
	defer rows.Close()

	for rows.Next() {
		var id, name string
		// Menggunakan pointer
		err := rows.Scan(&id, &name)
		if err != nil {
			panic(err)
		}
		fmt.Println(id, ":", name)
	}
}
