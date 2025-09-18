package go_database

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

/*
	VARCHAR | CHAR -> string
	INT | BIGINT -> int32 | int64
	FLOAT | DOUBLE -> float32 | float64
	BOOLEAN -> bool
	DATE, DATETIME, TIME, TIMESTAMPS -> time.Time
*/

func TestTypeData(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	rows, err := db.QueryContext(ctx,
		"SELECT id, name, email, balance, rating, created_at, birth_date, married FROM users")

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	for rows.Next() {
		var id, name string
		var email sql.NullString // untuk mengatasi data yang nil/null
		var balance int32
		var rating float32
		var createdAt, birthDate time.Time
		var married bool

		err := rows.Scan(&id, &name, &email, &balance, &rating, &createdAt, &birthDate, &married)
		if err != nil {
			panic(err)
		}

		fmt.Println(id, name, email.String, balance, rating, createdAt, birthDate, married)
	}
}
