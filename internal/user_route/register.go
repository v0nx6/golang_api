package userroute

import (
	"context"
	"errors"
	"go_api/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequire struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func UserRegister(pool *pgxpool.Pool, user *models.Users) (*models.Users, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	query := `
		INSERT INTO users (email, password)
		VALUES ($1, $2)
		RETURNING id, email, created_at, updated_at
	`

	data := &models.Users{}
	insertDB := pool.QueryRow(ctx, query, user.Email, user.Password).Scan(
		&data.ID,
		&data.Email,
		&data.Created_at,
		&data.Updated_at,
	)

	if insertDB != nil {
		return nil, insertDB
	}

	return data, nil
}

func UserRegisterHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userRegist := &RegisterRequire{}

		if err := ctx.BindJSON(userRegist); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if len(userRegist.Password) < 6 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "password at least more that 6 characters"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(userRegist.Password), bcrypt.DefaultCost)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user := &models.Users{
			Email:    userRegist.Email,
			Password: string(hash),
		}

		insertDB, err := UserRegister(pool, user)

		if err != nil {
			var pgv *pgconn.PgError
			if errors.As(err, &pgv) && pgv.Code == "23505" {
				ctx.JSON(http.StatusConflict, gin.H{"message": "email already used"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusCreated, insertDB)
	}
}
