package settings

import (
	"context"
	"errors"

	"GoHeadless/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collectionName = "system_settings"
const defaultDocID = "default"

type Repository interface {
	Get(ctx context.Context) (*domain.SystemSettings, error)
	Save(ctx context.Context, s *domain.SystemSettings) error
}

type repository struct {
	coll *mongo.Collection
}

func NewRepository(db *mongo.Database) Repository {
	return &repository{
		coll: db.Collection(collectionName),
	}
}

func (r *repository) Get(ctx context.Context) (*domain.SystemSettings, error) {
	var s domain.SystemSettings
	err := r.coll.FindOne(ctx, bson.M{"_id": defaultDocID}).Decode(&s)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *repository) Save(ctx context.Context, s *domain.SystemSettings) error {
	s.ID = defaultDocID
	opts := options.Replace().SetUpsert(true)
	_, err := r.coll.ReplaceOne(ctx, bson.M{"_id": defaultDocID}, s, opts)
	return err
}
