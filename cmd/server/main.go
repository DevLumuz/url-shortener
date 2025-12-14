package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	handlers "url-shortener/internal/adapters/handler/http"
	postgres "url-shortener/internal/adapters/storage/postgres"
	redisrepo "url-shortener/internal/adapters/storage/redis"
	"url-shortener/internal/core/services"
	"url-shortener/pkg"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file, using system env vars")
	}
	GIN_MODE := os.Getenv("GIN_MODE")
	PORT := os.Getenv("PORT")
	// conectar con postgres
	db, err := pkg.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close() // cerrar en caso de panic (fallback)

	//conectar con redis
	rd := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	// Inyeccion de dependencias
	pgrepo := postgres.NewRepo(db)
	rdrepo := redisrepo.NewRepo(rd)
	svc := services.NewService(rdrepo, pgrepo) // <-- inyeccion doble
	handler := handlers.NewHandler(svc)

	gin.SetMode(GIN_MODE)
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())

	router.POST("/url", handler.SaveUrl)
	router.GET("/:short_url", handler.ShortUrl)
	router.GET("/ping", handler.Ping)

	server := &http.Server{
		Addr:    PORT,
		Handler: router,
	}

	// levantar servidor en goroutine y dejar hilo principal para manejar el apagado
	go func() {
		log.Println("servidor iniciado en http://localhost:8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error on ListenAndServe: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // señal de Ctrl + C y señal de Doker para detener

	<-quit // esperar la señal para cerrar conexines y terminar solitudes pendientes
	log.Println("<----Señal recibida: apagando servidor... ----->")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// cerrar servidor con tiempo de 5 segundo (ShutDown gracefull)
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("error apagando el servidor con gracefull: %v", err)
	}
	// cerrar conexion con la base de datos
	if err := db.Close(); err != nil {
		log.Printf("error cerrando conexion con la base de datos: %v", err)
	}
	// cerrar conexion con redis
	if err := rd.Close(); err != nil {
		log.Printf("error cerrrando conexion con redis : %v", err)
	}
	log.Println("servidor apagado correctament")

}
