package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AuthRepository interface {
	GetByUserId(ctx context.Context, userId string) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error
	UpdateUserDetails(ctx context.Context, id string, u *model.User) (*model.User, error)
}

type authRepo struct {
	col *mongo.Collection
}

// CreateUser implements [AuthRepository].
func (a *authRepo) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {

	r, err := a.col.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	user.ID = r.InsertedID.(primitive.ObjectID)
	return user, nil
}

// GetByUserId implements [AuthRepository].
func (a *authRepo) GetByUserId(ctx context.Context, userId string) (*model.User, error) {
	var user model.User

	err := a.col.FindOne(ctx, bson.M{"userId": userId}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil

}

func (a *authRepo) DeleteUser(ctx context.Context, id string) error {
	idObj, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = a.col.DeleteOne(ctx, bson.M{"_id": idObj})
	if err != nil {
		return err
	}
	return nil
}

func (a *authRepo) UpdateUserDetails(ctx context.Context, id string, u *model.User) (*model.User, error) {
	idObj, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	res, err := a.col.UpdateOne(ctx, bson.M{"_id:": idObj}, bson.M{"$set": bson.M{
		"role":      u.Role,
		"address":   u.Address,
		"isActive":  u.IsActive,
		"updatedAt": time.Now().UTC(),
	}})

	if res.MatchedCount == 0 {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}

	return u, nil
}

func NewAuthRepo(col *mongo.Collection) AuthRepository {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	indexModel := mongo.IndexModel{
		Keys: map[string]interface{}{
			"userId": 1,
		},
		Options: options.Index().
			SetUnique(true).
			SetName("userId_unique_id"),
	}

	_, err := col.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Printf("Error creating index: %v", err)
	}
	return &authRepo{col: col}
}
