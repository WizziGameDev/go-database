package go_database

import (
	"context"
	"fmt"
	"strconv"
	"testing"
)

func TestPrepareStatement(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	// blueprint
	query := "INSERT INTO comments(email, comment) VALUES (?, ?)"
	statement, err := db.PrepareContext(ctx, query)
	defer statement.Close()

	if err != nil {
		panic(err)
	}

	for i := 0; i < 10; i++ {
		email := "test" + strconv.Itoa(i) + "@gmail.com"
		comment := "comment ke-" + strconv.Itoa(i)

		// Pakai blueprint berkali" dengan 1 koneksi db saja
		execContext, err := statement.ExecContext(ctx, email, comment)
		if err != nil {
			panic(err)
		}

		id, err := execContext.LastInsertId()
		if err != nil {
			panic(err)
		}

		fmt.Println("Result Data Of ID: ", id)
	}
}
