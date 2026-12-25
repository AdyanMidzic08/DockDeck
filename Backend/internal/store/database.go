package store

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"

	"github.com/go-sql-driver/mysql"
)

type Store struct {
	database *sql.DB
}

func Open(ctx context.Context) (*Store, error) {
	config := mysql.NewConfig()
	config.User = os.Getenv("DB_USER")
	config.Passwd = os.Getenv("DB_PASSWORD")
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT"))
	config.DBName = os.Getenv("DB_NAME")

	database, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	err = database.PingContext(ctx)
	if err != nil {
		database.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return &Store{database: database}, nil
}
