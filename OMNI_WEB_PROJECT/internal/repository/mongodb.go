package repository

import (
	"context"
	"omnistore/internal/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type mongoRepository struct {
	client *mongo.Client
	dbName string
}

func NewMongoRepository(client *mongo.Client) domain.ReviewMongoRepository {
	return &mongoRepository{client: client, dbName: "omnistore"}
}

func (m *mongoRepository) GetByProductID(ctx context.Context, productID int) ([]domain.Review, error) {
	if m.client == nil {
		// Rich mock reviews for Demo
		return []domain.Review{
			{ID: "mock-1", ProductID: productID, User: "Budi Santoso", Rating: 5, Comment: "Sangat responsif! Switch bluenya enak banget buat ngetik kodingan Golang berjam-jam."},
			{ID: "mock-2", ProductID: productID, User: "Siti Aminah", Rating: 4, Comment: "Desainnya elegan dan kokoh. Cuma RGB-nya kurang terang sedikit menurut saya."},
			{ID: "mock-3", ProductID: productID, User: "Alex TechReview", Rating: 5, Comment: "Absolutely stunning product. Konektivitasnya cepat dan materialnya terasa sangat mahal."},
			{ID: "mock-4", ProductID: productID, User: "Joko", Rating: 3, Comment: "Harganya lumayan mahal, tapi sepadan dengan kualitas yang didapat."},
		}, nil
	}

	col := m.client.Database(m.dbName).Collection("reviews")
	cursor, err := col.Find(ctx, bson.M{"product_id": productID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var reviews []domain.Review
	if err = cursor.All(ctx, &reviews); err != nil {
		return nil, err
	}
	return reviews, nil
}

func (m *mongoRepository) Insert(ctx context.Context, review *domain.Review) error {
	if m.client == nil {
		return nil
	}
	review.CreatedAt = time.Now()
	col := m.client.Database(m.dbName).Collection("reviews")
	_, err := col.InsertOne(ctx, review)
	return err
}
