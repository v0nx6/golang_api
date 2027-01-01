package route

import (
	"context"
	"go_api/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TodosModels struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

func CreateTodos(pool *pgxpool.Pool, title string, completed bool) (*models.Models, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		INSERT INTO todos_users (title, completed)
		VALUES ($1, $2)
		RETURNING id, title, created_at, updated_at, completed
	`

	todo := &models.Models{}
	insertDB := pool.QueryRow(ctx, query, title, completed).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Created_at,
		&todo.Updated_at,
		&todo.Completed,
	)

	if insertDB != nil {
		return nil, insertDB
	}

	return todo, nil

}

func CreateTodosHandler(poll *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		input := &TodosModels{}

		if err := ctx.ShouldBindJSON(input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		insert, err := CreateTodos(poll, input.Title, input.Completed)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, insert)
	}
}
