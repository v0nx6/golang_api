package main

import (
	"go_api/internal/config"
	"go_api/internal/database"
	"go_api/internal/route"
	userroute "go_api/internal/user_route"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Printf("something happen %v", err)
	}

	pool, err := database.Connect(cfg.DatabaseURl)
	if err != nil {
		log.Fatal("something happen ", err)
	}

	defer pool.Close()

	router := gin.Default()
	router.SetTrustedProxies(nil) //just some stuff

	// router.GET("/", route.GetRoute)
	api := router.Group("/api")
	{
		api.GET("/testing", route.GetRoute)
		api.POST("/addTodos", route.CreateTodosHandler(pool))
		api.GET("/getAll", route.GetTodosHandler(pool))
		api.DELETE("/delete/:id", route.DeleteTodosHandler(pool))
		api.GET("/getTodos/:id", route.GetTodosByIDHandler(pool))
	}

	auth := router.Group("/auth")
	{
		auth.POST("/register", userroute.UserRegisterHandler(pool))
		auth.GET("/my/:id", userroute.GetUserByIDHandler(pool))
		auth.POST("/login", userroute.UsersLoginHandler(pool, cfg.JWT))
		auth.DELETE("/delete", userroute.DeleteUserHandler(pool))
	}

	router.Run(":" + cfg.Port)
}
