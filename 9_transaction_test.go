package go_database

import (
	"context"
	"fmt"
	"strconv"
	"testing"
)

func TestTransaction(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	// Gunakan tx untuk query, exec, prepare | begin untuk memulai transaction
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		panic(err)
	}

	query := "INSERT INTO comments(email, comment) VALUES (?, ?)"

	for i := 0; i < 10; i++ {
		email := "test" + strconv.Itoa(i) + "@gmail.com"
		comment := "comment ke-" + strconv.Itoa(i)

		// Pakai blueprint berkali" dengan 1 koneksi db saja
		execContext, err := tx.ExecContext(ctx, query, email, comment)
		if err != nil {
			panic(err)
		}

		id, err := execContext.LastInsertId()
		if err != nil {
			panic(err)
		}

		fmt.Println("Result Data Of ID: ", id)
	}

	// Melakukan commit
	err = tx.Commit()
	if err != nil {
		// Gak jadi commit ke DB
		tx.Rollback()
		panic(err)
	}
}
