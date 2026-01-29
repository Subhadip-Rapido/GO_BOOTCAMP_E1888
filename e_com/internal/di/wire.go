//go:build wireinject
// +build wireinject

package di

import (
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/controller"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/db"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/repository"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/router"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"go.mongodb.org/mongo-driver/mongo"
)

type Config struct {
	MongoURI   string
	DBName     string
	UserCol    string
	ProductCol string
	Port       string
	JWTSecret  string
}

type UserCollection struct {
	*mongo.Collection
}

type ProductCollection struct {
	*mongo.Collection
}

func provideMongoClient(cfg Config) (*mongo.Client, error) {
	return db.ConnectMongo(cfg.MongoURI)
}

func provideUserCollection(client *mongo.Client, cfg Config) UserCollection {
	return UserCollection{
		Collection: client.Database(cfg.DBName).Collection(cfg.UserCol),
	}
}

func provideProductCollection(client *mongo.Client, cfg Config) ProductCollection {
	return ProductCollection{
		Collection: client.Database(cfg.DBName).Collection(cfg.ProductCol),
	}
}

func provideJWTSecret(cfg Config) string {
	return cfg.JWTSecret
}

func provideUserRepo(userCol UserCollection) repository.AuthRepository {
	return repository.NewAuthRepo(userCol.Collection)
}

func provideProductRepo(productCol ProductCollection) repository.ProductRepository {
	return repository.NewProductRepo(productCol.Collection)
}

// InitializeApp is a stub for Wire code generation.
// The actual implementation is generated in wire_gen.go
func InitializeApp(cfg Config) (*gin.Engine, func(), error) {
	wire.Build(
		provideMongoClient,

		provideUserCollection,
		provideProductCollection,

		provideUserRepo,
		provideProductRepo,

		provideJWTSecret,

		service.NewAuthService,
		service.NewProductService,

		controller.NewAuthController,
		controller.NewProductController,

		router.SetUpRouter,
	)
	return &gin.Engine{}, nil, nil

}
