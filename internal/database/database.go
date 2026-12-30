package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseUrl string) (*pgxpool.Pool, error) {
	ctx := context.Background()

	cfg, err := pgxpool.ParseConfig(databaseUrl)
	if err != nil {
		log.Printf("something happen %v", err)
		return nil, err
	}

	conn, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Printf("something happen %v", err)
		return nil, err
	}

	err = conn.Ping(ctx)
	if err != nil {
		log.Printf("something happen %v", err)
		conn.Close()
		return nil, err
	}

	log.Println("succes to connect to postgres DB")
	return conn, nil
}
