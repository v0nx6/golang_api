package userroute

import (
	"context"
	"errors"
	"go_api/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUserByID(pool *pgxpool.Pool, id string) (*models.Users, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		SELECT id, email, password, created_at, updated_at	
		FROM users
		WHERE id = $1	
	`

	data := &models.Users{}
	insertDB := pool.QueryRow(ctx, query, id).Scan(
		&data.ID,
		&data.Email,
		&data.Password,
		&data.Created_at,
		&data.Updated_at,
	)

	if insertDB != nil {
		return nil, insertDB
	}

	return data, nil
}

func GetUserByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userData := ctx.Param("id")

		result, err := GetUserByID(pool, userData)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, result)

	}
}
