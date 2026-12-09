package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"hadezbox/database"
	"hadezbox/handlers"
	"hadezbox/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Arquivo .env não encontrado; usando variáveis de ambiente do sistema.")
	}

	port := envOrDefault("PORT", "8080")
	origins := strings.Split(envOrDefault("FRONTEND_ORIGIN", "http://localhost:5180,http://127.0.0.1:5180"), ",")
	// Em produção (HTTPS), defina COOKIE_SECURE=true.
	secureCookie := envOrDefault("COOKIE_SECURE", "false") == "true"

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL não configurada. Defina a URL do PostgreSQL em backend/.env.")
	}
	db, err := database.Open(databaseURL)
	if err != nil {
		log.Fatalf("Não foi possível abrir o banco de dados: %v", err)
	}

	tmdb := services.NewTMDBService(os.Getenv("TMDB_READ_ACCESS_TOKEN"))
	if !tmdb.Configured() {
		log.Println("Aviso: TMDB_READ_ACCESS_TOKEN não configurado. As rotas de filmes responderão com erro até que o token seja definido em backend/.env.")
	}

	router := gin.Default()
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatalf("Falha ao configurar proxies: %v", err)
	}
	router.Use(cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Content-Type", "Accept"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	movieHandler := handlers.NewMovieHandler(tmdb)
	diaryHandler := handlers.NewDiaryHandler(db)
	authHandler := handlers.NewAuthHandler(db, secureCookie)

	api := router.Group("/api")
	api.Use(authHandler.LoadUser)
	api.GET("/health", movieHandler.Health)

	api.POST("/auth/signup", authHandler.SignUp)
	api.POST("/auth/signin", authHandler.SignIn)
	api.POST("/auth/signout", authHandler.SignOut)
	api.GET("/auth/me", authHandler.Me)

	api.GET("/movies/popular", movieHandler.Popular)
	api.GET("/movies/search", movieHandler.Search)
	api.GET("/movies/genres", movieHandler.Genres)
	api.GET("/movies/:id", movieHandler.Details)
	api.GET("/movies/:id/credits", movieHandler.Credits)

	peopleHandler := handlers.NewPeopleHandler(db, tmdb)
	api.GET("/people/search", peopleHandler.Search)
	api.GET("/people/:id", peopleHandler.Director)

	profileHandler := handlers.NewProfileHandler(db)
	profile := api.Group("/profile", handlers.RequireUser)
	profile.GET("", profileHandler.Get)
	profile.PUT("", profileHandler.Update)

	// Sorteio personalizado: um filme que ainda não está no diário. Só lê, nunca registra.
	pickHandler := handlers.NewPickHandler(db, tmdb)
	api.GET("/pick", handlers.RequireUser, pickHandler.Random)

	// Preferências permanentes do sorteio (época do cinema).
	preferencesHandler := handlers.NewPreferencesHandler(db)
	preferences := api.Group("/preferences", handlers.RequireUser)
	preferences.GET("", preferencesHandler.Get)
	preferences.PUT("", preferencesHandler.Update)

	diary := api.Group("/diary", handlers.RequireUser)
	diary.GET("", diaryHandler.List)
	diary.GET("/:tmdbId", diaryHandler.Get)
	diary.POST("", diaryHandler.Upsert)
	diary.DELETE("/:tmdbId", diaryHandler.Delete)

	// Quero assistir: o filme sai da lista quando entra no diário.
	watchlistHandler := handlers.NewWatchlistHandler(db)
	watchlist := api.Group("/watchlist", handlers.RequireUser)
	watchlist.GET("", watchlistHandler.List)
	watchlist.GET("/:tmdbId", watchlistHandler.Get)
	watchlist.POST("", watchlistHandler.Add)
	watchlist.DELETE("/:tmdbId", watchlistHandler.Delete)

	// Importação de listas: a prévia não grava nada; o commit só cria registros novos.
	importHandler := handlers.NewImportHandler(db, tmdb)
	imports := api.Group("/import", handlers.RequireUser)
	imports.POST("/preview", importHandler.Preview)
	imports.POST("/commit", importHandler.Commit)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rota não encontrada.", "code": "not_found"})
	})

	address := "127.0.0.1:" + port
	log.Printf("Hadezbox backend em http://localhost:%s", port)
	if err := router.Run(address); err != nil {
		log.Fatalf("Falha ao iniciar o servidor: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
