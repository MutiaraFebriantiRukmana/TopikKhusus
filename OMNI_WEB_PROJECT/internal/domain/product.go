package domain

import (
	"context"
	"time"
)

// Product represents a product stored in SQL
type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}

// CartItem represents an item in the shopping cart for checkout
type CartItem struct {
	ProductID int `json:"id"`
	Qty       int `json:"qty"`
}

// Review represents a product review stored in MongoDB
type Review struct {
	ID        string    `json:"id,omitempty" bson:"_id,omitempty"`
	ProductID int       `json:"product_id" bson:"product_id"`
	User      string    `json:"user" bson:"user"`
	Rating    int       `json:"rating" bson:"rating"`
	Comment   string    `json:"comment" bson:"comment"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

// ProductUsecase defines the interface for business logic
type ProductUsecase interface {
	GetProduct(ctx context.Context, id int) (*Product, error)
	GetAllProducts(ctx context.Context) ([]Product, error)
	SearchProducts(ctx context.Context, query string) ([]Product, error)
	AddReview(ctx context.Context, review *Review) error
	GetProductReviews(ctx context.Context, productID int) ([]Review, error)
	SummarizeReviews(ctx context.Context, productID int) (string, error)
	Checkout(ctx context.Context, items []CartItem) error
}

// ProductMySQLRepository interface
type ProductMySQLRepository interface {
	GetByID(ctx context.Context, id int) (*Product, error)
	GetAllProducts(ctx context.Context) ([]Product, error)
	UpdateStock(ctx context.Context, id int, qty int) error
	// Other SQL methods...
}

// ProductElasticRepository interface for full-text search
type ProductElasticRepository interface {
	Search(ctx context.Context, query string) ([]Product, error)
	IndexProduct(ctx context.Context, p *Product) error
}

// ProductRedisRepository interface for caching
type ProductRedisRepository interface {
	Get(ctx context.Context, id int) (*Product, error)
	Set(ctx context.Context, p *Product) error
}

// ReviewMongoRepository interface
type ReviewMongoRepository interface {
	GetByProductID(ctx context.Context, productID int) ([]Review, error)
	Insert(ctx context.Context, review *Review) error
}
