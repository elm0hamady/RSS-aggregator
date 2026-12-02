package main

import (
    "fmt"
	"log"
	"os"
	"net/http"
	"github.com/joho/godotenv"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"database/sql"
	"rssagg/internal/database"
	"time"
	_ "github.com/lib/pq"
)

type apiconfig struct {
	db *database.Queries
}

func main() {
	godotenv.Load()
	port := os.Getenv("port")
	if port == "" {
		log.Fatal("Port not specified in .env file")
	}	
	fmt.Println("Port:", port) 

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL not specified in .env file")
	}
	
	conn , eror := sql.Open("postgres", dbURL)
	if eror != nil {
		log.Fatal("Failed to connect to database:", eror)
	}
	db := database.New(conn)
	apicnfg := apiconfig{
		db: db,
	}

	go startScraping(db, time.Minute, 10)

	router := chi.NewRouter()	
	v1router := chi.NewRouter()
	v1router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: false,
		MaxAge:         300,
	}))

	v1router.Get("/health", handlerErr)
	v1router.Get("/readiness", handlerReadiness) 
	v1router.Post("/users", apicnfg.handlerCreateUser)
	v1router.Get("/users", apicnfg.authMiddleware(apicnfg.handlergetUser))
	v1router.Post("/feeds", apicnfg.authMiddleware(apicnfg.handlerCreateFeed))
	v1router.Get("/feeds", apicnfg.handlerGetFeeds)
	v1router.Post("/feed_follows", apicnfg.authMiddleware(apicnfg.handlerCreateFeedFollow))
	v1router.Delete("/feed_follows/{feed_follow_id}", apicnfg.authMiddleware(apicnfg.handlerDeleteFeedFollow))
	v1router.Get("/feed_follows", apicnfg.authMiddleware(apicnfg.handlerGetFeedFollows))
	v1router.Get("/posts", apicnfg.authMiddleware(apicnfg.handlergetFollowedPosts))
	router.Mount("/v1", v1router)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}
	log.Printf("Starting server on port %s", port)
	errr := srv.ListenAndServe()
	if errr != nil {
		log.Fatalf("Server failed to start: %v", errr)
	}
}