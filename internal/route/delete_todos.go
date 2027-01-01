package route

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DeleteTodos(pool *pgxpool.Pool, id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
	 DELETE FROM todos_users
	 WHERE id = $1
	`

	executed, err := pool.Exec(ctx, query, id)

	if err != nil {
		return err
	}

	if executed.RowsAffected() == 0 {
		return fmt.Errorf("cannot find %d", id)
	}

	return nil
}

func DeleteTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idstr := ctx.Param("id")

		succes, err := strconv.Atoi(idstr)

		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		err = DeleteTodos(pool, succes)

		if err != nil {
			if err.Error() == "cannot find "+idstr {
				ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		ctx.JSON(http.StatusOK, gin.H{"message": "succes deleted todos"})
	}
}
