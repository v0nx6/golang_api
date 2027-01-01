package route

import (
	"context"
	"go_api/internal/models"
	"net/http"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetTodos(pool *pgxpool.Pool) ([]models.Models, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		SELECT id, title, completed, created_at, updated_at
		FROM todos_users
		ORDER BY created_at DESC
	`

	rows, err := pool.Query(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	todos := []models.Models{}

	for rows.Next() {
		todo := &models.Models{}

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.Created_at,
			&todo.Updated_at,
		)

		if err != nil {
			return nil, err
		}

		todos = append(todos, *todo)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func GetTodosHandler(poll *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		todos, err := GetTodos(poll)

		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, todos)
	}
}
