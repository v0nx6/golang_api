package userroute

import (
	"context"
	"go_api/internal/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUserByID(pool *pgxpool.Pool, user *models.Users) (*models.Users, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		SELECT id, email, password, created_at, updated_at	
		FROM users
		WHERE id = $1
	`

	data := &models.Users{}
	insertDB := pool.QueryRow(ctx, query, user.Email, user.Password).Scan(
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

	}
}
