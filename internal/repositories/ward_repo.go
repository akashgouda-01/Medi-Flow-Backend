package repositories

import (
	"context"
	"mediflow/backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type WardRepository struct {
	collection *mongo.Collection
}

func NewWardRepository(db *mongo.Database) *WardRepository {
	return &WardRepository{
		collection: db.Collection("wards"),
	}
}

func (r *WardRepository) FindAll() ([]models.Ward, error) {
	var wards []models.Ward
	cursor, err := r.collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &wards); err != nil {
		return nil, err
	}
	return wards, nil
}