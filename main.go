package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	conn, err := pgx.Connect(context.Background(), "postgres://postgres:04brehr3F!@localhost:5432/TEST?sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	var name string
	var email string
	err = conn.QueryRow(
		context.Background(),
		"INSERT INTO test (name, email) VALUES ($1, $2) RETURNING name, email;",
		"John Doe", "john.doe@example.com",
	).Scan(&name, &email)
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}
}
