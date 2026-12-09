package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"URLShortner/database"
	"URLShortner/handlers"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET must be set to a random value of at least 32 characters")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	router := mux.NewRouter()
	handlers.New(db).RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("URL shortener listening on http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}
