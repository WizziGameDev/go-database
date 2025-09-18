package go_database

import (
	"context"
	"fmt"
	"testing"
)

func TestInsertToTable(t *testing.T) {

	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	// Insert, update, delete, tidak return hasil
	_, err := db.ExecContext(ctx, "INSERT INTO customer(id, name) VALUES ('adam', 'Adam')")
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully inserted to table")
}
