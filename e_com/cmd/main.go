package main

import (
	"log"
	"os"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/di"
)

func mustGetEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func main() {
	mongoURI := mustGetEnv("MONGO_URI", "mongodb://localhost:27017")
	dbName := mustGetEnv("MONGO_DB", "e_com_db")
	userCol := mustGetEnv("MONGO_USER_COL", "users")
	productCol := mustGetEnv("MONGO_PRODUCT_COL", "products")
	port := mustGetEnv("POST", "5080")
	jwtSecret := mustGetEnv("JWT_SECRET", "my-secret-key")

	cfg := di.Config{
		MongoURI:   mongoURI,
		DBName:     dbName,
		UserCol:    userCol,
		ProductCol: productCol,
		Port:       port,
		JWTSecret:  jwtSecret,
	}

	route, cleanup, err := di.InitializeApp(cfg)

	if err != nil {
		log.Fatal("Failed to initialize the application: ", err)
	}

	defer cleanup()

	if err := route.Run(":" + port); err != nil {
		log.Fatal("Failed to run the server: ", err)
	}

}
