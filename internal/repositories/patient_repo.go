package repositories

import (
	"context"
	"mediflow/backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PatientRepository struct {
	collection *mongo.Collection
}

func NewPatientRepository(db *mongo.Database) *PatientRepository {
	return &PatientRepository{
		collection: db.Collection("patients"),
	}
}

func (r *PatientRepository) FindAll() ([]models.Patient, error) {
	var patients []models.Patient
	cursor, err := r.collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &patients); err != nil {
		return nil, err
	}
	return patients, nil
}