package server

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "goakm/docs"
	"goakm/internal/adapters"
	"goakm/internal/adapters/postgres"
	"goakm/internal/usecase"

	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           My Clean Architecture API
// @version         1.0
// @description     A simple user API built with Clean Architecture in Go
// @host            localhost:8080
// @BasePath        /
func Run() {
	var (
		host     = os.Getenv("HOST")
		port     = os.Getenv("PORT")
		user     = os.Getenv("USER")
		password = os.Getenv("PASS")
		dbname   = os.Getenv("DB_NAME")
	)

	fmt.Println(host)
	psqlInfo := fmt.Sprintf("host=%s port=%v user=%s "+"password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	fmt.Println(psqlInfo)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}
	defer db.Close()

	userRepo := postgres.NewUserRepository(db)
	tokenRepo := postgres.NewRefreshTokenRepository(db)
	userUseCase := usecase.NewUserUseCase(userRepo, tokenRepo)
	userHandler := adapters.NewUserHandler(userUseCase)

	rtr := http.NewServeMux()
	rtr.HandleFunc("POST /users", userHandler.CreateUser)
	rtr.HandleFunc("GET /users/{id}", userHandler.GetUser)
	rtr.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)
	rtr.HandleFunc("POST /signup", userHandler.CreateNewUser)
	rtr.HandleFunc("POST /signin", userHandler.GetNewUser)
	rtr.HandleFunc("GET /test", adapters.AuthMiddleware(userHandler.Test))
	rtr.HandleFunc("GET /refresh", userHandler.Refresh)

	Port := "8080"
	fmt.Printf("server started on port: %v\n", Port)

	if err := http.ListenAndServe(":"+Port, rtr); err != nil {
		log.Fatal("error server failed:", err)
	}
}
