package repository

import (
	"context"
	"go_api/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTodos(pool *pgxpool.Pool, title string, completed bool) (*models.Models, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO todos_users (title, completed)
		VALUES ($1, $2)
		RETURNING id, title, created_at, updated_at, completed
	`

	todo := &models.Models{}
	err := pool.QueryRow(ctx, query, title, completed).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Created_at,
		&todo.Updated_at,
		&todo.Completed,
	)

	if err != nil {
		return nil, err
	}

	return todo, nil
}
