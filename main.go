package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/TeamDiamond524/Chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
    fileserverHits atomic.Int32
    dbQueires *database.Queries
    platform string
}

func main() {
    fmt.Printf("Starting server\n")
    godotenv.Load()
    dbURL := os.Getenv("DB_URL")

    db, err := sql.Open("postgres", dbURL)
    if err != nil {
        fmt.Printf("Failed to connect with database, %s", err)
        return
    }

    var apiCfg apiConfig
    mux := http.NewServeMux()

    fmt.Printf("Setting up database connection\n")
    apiCfg.dbQueires = database.New(db)
    apiCfg.platform = os.Getenv("PLATFORM")

    fmt.Printf("Setting up handlers\n")
    mux.HandleFunc("GET /api/healthz", ReadinessHandler)
    mux.HandleFunc("GET /admin/metrics", apiCfg.MetricsHandler)
    mux.HandleFunc("POST /admin/reset",   apiCfg.ResetHandler)
    mux.HandleFunc("POST /api/chirps", apiCfg.CreateChirpHandler)
    mux.HandleFunc("GET /api/chirps", apiCfg.GetAllChirpsHandler)
    mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.GetChirpHandler)
    mux.HandleFunc("POST /api/users", apiCfg.CreateUserHandler)
    mux.HandleFunc("POST /api/login", apiCfg.LoginHandler)

    mux.Handle("/app/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(http.FileServer(http.Dir(".")))))

    server := http.Server{
        Handler: mux,
        Addr: ":8080",
    }

    fmt.Printf("Server is set up\n")
    if err := server.ListenAndServe(); err != nil {
        fmt.Printf("Error while running server: %s", err)
    }
    fmt.Printf("Closing server\n")
}

