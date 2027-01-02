package userroute

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type DeleteAccountRequire struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func DeleteUser(pool *pgxpool.Pool, email string, password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM users
		WHERE email = $1
	`

	executed, err := pool.Exec(ctx, query, email)

	if err != nil {
		return err
	}

	if executed.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func DeleteUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		input := &DeleteAccountRequire{}

		if err := ctx.ShouldBindBodyWithJSON(input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userData, err := UsersLogin(pool, input.Email)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "email not found"})
				return
			}
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(userData.Password), []byte(input.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "wrong password"})
			return
		}

		if err := DeleteUser(pool, input.Email, input.Password); err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"message": "succes to delete profile"})
	}
}
