package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"my-pvz-service/internal/database"
	"my-pvz-service/internal/handlers"
	"my-pvz-service/internal/repository"
	"my-pvz-service/internal/services"
)

type appConfig struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func main() {
	cfg := loadConfig()

	db, err := database.NewDB(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		log.Fatal("Ошибка при применении схемы:", err)
	}

	teamRepo := repository.NewTeamRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)
	prRepo := repository.NewPullRequestRepository(db.DB)
	prService := services.NewPRService(db.DB, teamRepo, userRepo, prRepo)

	teamHandler := handlers.NewTeamHandler(teamRepo)
	userHandler := handlers.NewUserHandler(teamRepo, userRepo)
	prHandler := handlers.NewPRHandler(prService)

	router := buildRouter(teamHandler, userHandler, prHandler)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Сервис запущен на порту", cfg.Port)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Ошибка сервера:", err)
		}
	}()

	<-stop

	log.Println("Выключаем сервер...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Ошибка при завершении сервера:", err)
	}
}

func loadConfig() appConfig {
	return appConfig{
		Port:       getenv("HTTP_PORT", "8080"),
		DBHost:     getenv("DB_HOST", "localhost"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBUser:     getenv("DB_USER", "pvz_user"),
		DBPassword: getenv("DB_PASSWORD", "pvz_password"),
		DBName:     getenv("DB_NAME", "pvz_service"),
	}
}

func getenv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func buildRouter(
	teamHandler *handlers.TeamHandler,
	userHandler *handlers.UserHandler,
	prHandler *handlers.PRHandler,
) http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}).Methods(http.MethodGet)

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/teams", teamHandler.CreateTeam).Methods(http.MethodPost)
	api.HandleFunc("/teams/{teamId:[0-9]+}/users", userHandler.CreateUser).Methods(http.MethodPost)
	api.HandleFunc("/users/{userId:[0-9]+}/activity", userHandler.UpdateActivity).Methods(http.MethodPatch)

	api.HandleFunc("/pull-requests", prHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/pull-requests/{prId:[0-9]+}", prHandler.Get).Methods(http.MethodGet)
	api.HandleFunc("/pull-requests/{prId:[0-9]+}/reviewers/{reviewerId:[0-9]+}/reassign", prHandler.Reassign).Methods(http.MethodPost)
	api.HandleFunc("/pull-requests/{prId:[0-9]+}/merge", prHandler.Merge).Methods(http.MethodPost)

	api.HandleFunc("/users/{userId:[0-9]+}/assigned-prs", prHandler.ListAssignedToUser).Methods(http.MethodGet)

	return r
}
