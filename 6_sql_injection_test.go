package go_database

import (
	"context"
	"fmt"
	"testing"
)

func TestSqlInjection(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	username := "admin'; #" // SQL Injection, jangan hardcode parameter variable di query sql
	password := "admin"

	query := "select username from members WHERE username = '" + username + "' AND password='" + password + "' LIMIT 1	"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}

		fmt.Println("Login success", username)
	} else {
		fmt.Println("Login fail")
	}
}

func TestSqlInjectionSafe(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	username := "admin'; #" // SQL Injection, jangan hardcode parameter variable di query sql via penggabungan string
	password := "admin"

	// Pakai (?) di query untuk menangani sql injection
	query := "select username from members WHERE username = ? AND password = ? LIMIT 1	"
	rows, err := db.QueryContext(ctx, query, username, password)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}

		fmt.Println("Login success", username)
	} else {
		fmt.Println("Login fail")
	}
}

func TestExecSqlInjection(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()

	username := "admin'; #"
	password := "admin"

	query := "INSERT INTO members (username, password) VALUES (?, ?)"
	_, err := db.ExecContext(ctx, query, username, password)

	if err != nil {
		panic(err)
	}

	fmt.Println("Insert Data Successfully")
}
