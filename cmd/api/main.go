package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"
    
	_ "github.com/go-sql-driver/mysql"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/henriquelsz/go-crud-api/internal/adapters/repository"
	"github.com/henriquelsz/go-crud-api/internal/adapters/rest"
	"github.com/henriquelsz/go-crud-api/internal/usecases"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN is required")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("sql open: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	songRepo := repository.NewSongRepository(db)
	songService := usecases.NewSongUsecase(songRepo)
	songController := rest.NewSongController(songService)

	router := gin.Default()

	songs := router.Group("/songs")
	{
		songs.POST("", songController.CreateSong)
		songs.GET("/:id", songController.GetSongByID)
		songs.GET("", songController.ListSongs)
		songs.DELETE("/:id", songController.DeleteSong)
		songs.GET("/search", songController.SearchSongs)
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("server is running on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("http listen and serve: %v", err)
	}
}
	
	