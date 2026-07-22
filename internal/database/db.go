package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func NewDB() (*pgxpool.Pool, error) {

	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	dbURL := os.Getenv("DATABASE_URL")

	db, err := pgxpool.New(
		context.Background(), dbURL,
	)

	if err != nil {
		return nil, err
	}

	err = db.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	fmt.Println("Database Connected")

	return db, nil
}
