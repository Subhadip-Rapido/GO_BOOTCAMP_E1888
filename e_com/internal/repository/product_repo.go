package repository

import (
	"context"
	"log"
	"time"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductRepository interface {
	AddNewProduct(ctx context.Context, product *model.Product) (*model.Product, error)
	GetAllProducts(ctx context.Context) ([]*model.Product, error)
	UpdateProduct(ctx context.Context, productId string, u *model.Product) (*model.Product, error)
	DeleteProduct(ctx context.Context, productId string) error
}

type productRepo struct {
	col *mongo.Collection
}

func (p *productRepo) AddNewProduct(ctx context.Context, product *model.Product) (*model.Product, error) {
	product.CreatedAt = time.Now().UTC()
	product.UpdatedAt = time.Now().UTC()
	r, err := p.col.InsertOne(ctx, product)
	if err != nil {
		return nil, err
	}
	product.ProductID = r.InsertedID.(primitive.ObjectID)

	return product, nil
}

func (p *productRepo) GetAllProducts(ctx context.Context) ([]*model.Product, error) {
	var products []*model.Product

	cursor, err := p.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var product model.Product
		if err := cursor.Decode(&product); err != nil {
			return nil, err
		}
		products = append(products, &product)
	}

	return products, nil

}

// UpdateProduct implements [ProductRepository].
func (p *productRepo) UpdateProduct(ctx context.Context, productId string, u *model.Product) (*model.Product, error) {
	pId, err := primitive.ObjectIDFromHex(productId)

	if err != nil {
		return nil, err
	}
	_, err = p.col.UpdateOne(ctx, bson.M{"_id": pId}, bson.M{"$set": bson.M{
		"stock": u.Stock,
		"price": u.Price,
	}})
	if err != nil {
		return nil, err
	}

	return u, nil

}

func (p *productRepo) DeleteProduct(ctx context.Context, productid string) error {
	pid, err := primitive.ObjectIDFromHex(productid)
	if err != nil {
		return err
	}
	_, err = p.col.DeleteOne(ctx, bson.M{"_id": pid})
	if err != nil {
		return err
	}
	return nil
}

func NewProductRepo(col *mongo.Collection) ProductRepository {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{
			Keys: map[string]interface{}{
				"sku": 1,
			},
			Options: options.Index().SetUnique(true).SetName("sku_unique_ids"),
		}, {
			Keys: map[string]interface{}{
				"category": 1,
			},
			Options: options.Index().SetName("category_idx"),
		}, {
			Keys: map[string]interface{}{
				"price": 1,
			},
			Options: options.Index().SetName("price_idx"),
		}, {
			Keys: map[string]interface{}{
				"category": 1,
				"price":    1,
			},
			Options: options.Index().SetName("category_price_idx"),
		},
	}
	_, err := col.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		log.Printf("Error creating indexes: %v", err)
	}
	return &productRepo{
		col: col,
	}
}
