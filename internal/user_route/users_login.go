package userroute

import (
	"context"
	"errors"
	"go_api/internal/models"
	"go_api/internal/route"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type LoginReuqire struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func UsersLogin(pool *pgxpool.Pool, email string) (*models.Users, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		SELECT id, email, password, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	login := &models.Users{}
	err := pool.QueryRow(ctx, query, email).Scan(
		&login.ID,
		&login.Email,
		&login.Password,
		&login.Created_at,
		&login.Updated_at,
	)

	if err != nil {
		return nil, err
	}

	return login, nil
}

func UsersLoginHandler(pool *pgxpool.Pool, secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		loginData := &LoginReuqire{}

		if err := ctx.ShouldBindBodyWithJSON(loginData); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		data, err := UsersLogin(pool, loginData.Email)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "email not found"})
				return
			}
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(data.Password), []byte(loginData.Password)); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "wrong password stupid"})
			return
		}

		token, err := route.JWTGenerate(data, secret)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "login succes",
			"token":   token,
			"user": gin.H{
				"id":    data.ID,
				"email": data.Email,
			},
		})

	}
}
