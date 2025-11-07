package repository

import (
	"context"
	"fmt"
	d "gohex101/internal/core/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoCoffeesRepository struct {
	Collection *mongo.Collection
}

func NewMongoCoffeesRepository(col *mongo.Collection) *MongoCoffeesRepository {
	return &MongoCoffeesRepository{Collection: col}
}

func (r *MongoCoffeesRepository) GetAllCoffees(ctx context.Context) ([]*d.Coffee, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{})
	if err != nil {
		fmt.Println("❌ error ตอน Find:", err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var coffees []*d.Coffee
	if err := cursor.All(ctx, &coffees); err != nil {
		fmt.Println("❌ error ตอน Decode:", err)
		return nil, err
	}

	return coffees, nil
}

func (r *MongoCoffeesRepository) CreateCoffee(ctx context.Context, coffee *d.Coffee) (*d.Coffee, error) {
	res, err := r.Collection.InsertOne(ctx, coffee)
	if err != nil {
		return nil, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		coffee.ID = oid
	}
	return coffee, nil
}
func (r *MongoCoffeesRepository) GetCoffeeByID(ctx context.Context, id string) (*d.Coffee, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	coffee := &d.Coffee{}
	err = r.Collection.FindOne(ctx, bson.M{"_id": objID}).Decode(coffee)
	if err != nil {
		return nil, err
	}
	return coffee, nil
}

func (r *MongoCoffeesRepository) UpdateCoffeeByID(ctx context.Context, id string, coffee *d.Coffee) (*d.Coffee, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	update := bson.M{
		"$set": coffee,
	}
	_, err = r.Collection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return nil, err
	}

	updatedCoffee := &d.Coffee{}
	err = r.Collection.FindOne(ctx, bson.M{"_id": objID}).Decode(updatedCoffee)
	if err != nil {
		return nil, err
	}
	return updatedCoffee, nil
}
