package route

import (
	"context"
	"go_api/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetTodosByID(pool *pgxpool.Pool, id int) (*models.Models, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
	SELECT id, title, created_at, updated_at, completed 
	FROM todos_users
	WHERE id = $1
	`

	todo := &models.Models{}
	inserDB := pool.QueryRow(ctx, query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Created_at,
		&todo.Updated_at,
		&todo.Completed,
	)

	if inserDB != nil {
		return nil, inserDB
	}

	return todo, nil
}

func GetTodosByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idstr := ctx.Param("id")

		succes, err := strconv.Atoi(idstr)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := GetTodosByID(pool, succes)

		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, result)
	}
}
