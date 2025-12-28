package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
  "github.com/go-chi/cors"
)

func main() {

	godotenv.Load(".env")

	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("PORT is not found")
	}


  router := chi.NewRouter()

  router.Use(cors.Handler(cors.Options{
    AllowedOrigins: []string{"*"},
    AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowedHeaders: []string{"*"},
    ExposedHeaders: []string{"Link"},
    MaxAge:         300,
  }))

  v1Router := chi.NewRouter()
  v1Router.Get("/healthy", handlerReadiness)
  v1Router.Get("/err", handleErr)

  router.Mount("/v1", v1Router)

  srv := &http.Server{
    Handler: router,
    Addr:    ":" + portString,
  }
  
  log.Printf("Server starting on port %v", portString)
  err := srv.ListenAndServe()
  if err != nil {
    log.Fatal(err)
  }
	fmt.Println("Server will start at port:", portString)
}
