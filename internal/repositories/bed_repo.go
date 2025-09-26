package repositories

import (
	"context"
	"mediflow/backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// BedRepository interacts with the beds collection.
type BedRepository struct {
	collection *mongo.Collection
}

// NewBedRepository creates a new BedRepository.
func NewBedRepository(db *mongo.Database) *BedRepository {
	return &BedRepository{
		collection: db.Collection("beds"),
	}
}

// FindAll retrieves all beds from the database.
func (r *BedRepository) FindAll() ([]models.Bed, error) {
	var beds []models.Bed
	cursor, err := r.collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &beds); err != nil {
		return nil, err
	}

	return beds, nil
}