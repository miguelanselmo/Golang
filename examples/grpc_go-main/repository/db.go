package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"grpc_go/config"
	model "grpc_go/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type dbHandler interface {
	GetUser(id string) (*model.User, error)
	CreateUser(user model.User) (*mongo.InsertOneResult, error)
	UpdateUser(id string, user model.User) (*mongo.UpdateResult, error)
	DeleteUser(id string) (*mongo.DeleteResult, error)
	GetAllUsers() ([]*model.User, error)
}

type DB struct {
	client *mongo.Client
}

func newConnection(ctx context.Context) (*mongo.Client, error) {
	opts := new(options.ClientOptions).ApplyURI(config.EnvMongoURI())

	client, err := mongo.NewClient(opts)
	if err != nil {
		return nil, err
	}

	err = client.Connect(ctx)
	if err != nil {
		return nil, err
	}
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err

	}

	return client, nil
}

func NewDBHandler() dbHandler {
	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	client, err := newConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to MongoDB")
	return &DB{client: client}
}

func colHelper(db *DB) *mongo.Collection {
	return db.client.Database("grpc").Collection("User")
}

func (db *DB) CreateUser(user model.User) (*mongo.InsertOneResult, error) {
	col := colHelper(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newUser := model.User{
		Id:       user.Id, //primitive.NewObjectID(),
		Name:     user.Name,
		Location: user.Location,
		Title:    user.Title,
	}

	res, err := col.InsertOne(ctx, newUser)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (db *DB) GetUser(id string) (*model.User, error) {
	col := colHelper(db)
	var user model.User
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objId, _ := primitive.ObjectIDFromHex(id)

	err := col.FindOne(ctx, bson.M{"_id": objId}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, err
}

func (db *DB) UpdateUser(id string, user model.User) (*mongo.UpdateResult, error) {
	col := colHelper(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objId, _ := primitive.ObjectIDFromHex(id)
	update := bson.M{"name": user.Name, "location": user.Location, "title": user.Title}
	result, err := col.UpdateOne(ctx, bson.M{"_id": objId}, bson.M{"$set": update})
	if err != nil {
		return nil, err
	}

	return result, err
}

func (db *DB) DeleteUser(id string) (*mongo.DeleteResult, error) {
	col := colHelper(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objId, _ := primitive.ObjectIDFromHex(id)
	result, err := col.DeleteOne(ctx, bson.M{"_id": objId})
	if err != nil {
		return nil, err
	}
	return result, err
}

func (db *DB) GetAllUsers() ([]*model.User, error) {
	col := colHelper(db)
	var users []*model.User
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	results, err := col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	for results.Next(ctx) {
		var singleUser *model.User
		if err = results.Decode(&singleUser); err != nil {
			return nil, err
		}
		users = append(users, singleUser)
	}
	return users, err
}
