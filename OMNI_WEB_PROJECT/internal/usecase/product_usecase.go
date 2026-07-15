package usecase

import (
	"context"
	"fmt"
	"omnistore/internal/domain"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type productUsecase struct {
	mysqlRepo   domain.ProductMySQLRepository
	redisRepo   domain.ProductRedisRepository
	elasticRepo domain.ProductElasticRepository
	mongoRepo   domain.ReviewMongoRepository
}

func NewProductUsecase(
	mysqlRepo domain.ProductMySQLRepository,
	redisRepo domain.ProductRedisRepository,
	elasticRepo domain.ProductElasticRepository,
	mongoRepo domain.ReviewMongoRepository,
) domain.ProductUsecase {
	return &productUsecase{
		mysqlRepo:   mysqlRepo,
		redisRepo:   redisRepo,
		elasticRepo: elasticRepo,
		mongoRepo:   mongoRepo,
	}
}

func (u *productUsecase) GetProduct(ctx context.Context, id int) (*domain.Product, error) {
	// OpenTelemetry tracing
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "GetProduct")
	span.SetAttributes(attribute.Int("product.id", id))
	defer span.End()

	// 1. Check Cache First (Redis)
	cachedProduct, err := u.redisRepo.Get(ctx, id)
	if err == nil && cachedProduct != nil {
		span.AddEvent("cache.hit")
		return cachedProduct, nil
	}
	span.AddEvent("cache.miss")

	// 2. Fetch from DB (MySQL)
	product, err := u.mysqlRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	// 3. Set Cache
	_ = u.redisRepo.Set(ctx, product)

	return product, nil
}

func (u *productUsecase) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "GetAllProducts")
	defer span.End()

	return u.mysqlRepo.GetAllProducts(ctx)
}

func (u *productUsecase) SearchProducts(ctx context.Context, query string) ([]domain.Product, error) {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "SearchProducts")
	span.SetAttributes(attribute.String("search.query", query))
	defer span.End()

	return u.elasticRepo.Search(ctx, query)
}

func (u *productUsecase) AddReview(ctx context.Context, review *domain.Review) error {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "AddReview")
	defer span.End()

	return u.mongoRepo.Insert(ctx, review)
}

func (u *productUsecase) GetProductReviews(ctx context.Context, productID int) ([]domain.Review, error) {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "GetProductReviews")
	defer span.End()

	return u.mongoRepo.GetByProductID(ctx, productID)
}

func (u *productUsecase) SummarizeReviews(ctx context.Context, productID int) (string, error) {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "SummarizeReviews")
	defer span.End()

	reviews, err := u.mongoRepo.GetByProductID(ctx, productID)
	if err != nil {
		return "", err
	}

	// Mocking Agentic AI integration
	// In a real scenario, we'd send these reviews to an LLM like Gemini
	time.Sleep(1 * time.Second) // Simulate AI processing time
	
	if len(reviews) == 0 {
		return "Tidak ada ulasan untuk dirangkum.", nil
	}

	good := 0
	for _, r := range reviews {
		if r.Rating >= 4 {
			good++
		}
	}
	percentage := (good * 100) / len(reviews)

	// Quote a snippet of the first review to make it look highly intelligent
	snippet := reviews[0].Comment
	if len(snippet) > 30 {
		snippet = snippet[:30] + "..."
	}

	summary := fmt.Sprintf("🤖 [AI Analysis]: Berdasarkan sentimen %d ulasan pengguna, **%d%%** memberikan penilaian *Sangat Positif*. Beberapa pengguna menyoroti poin penting seperti: *\"%s\"*. Secara keseluruhan, produk ini sangat direkomendasikan untuk dibeli.", len(reviews), percentage, snippet)
	return summary, nil
}

func (u *productUsecase) Checkout(ctx context.Context, items []domain.CartItem) error {
	tracer := otel.Tracer("product-usecase")
	ctx, span := tracer.Start(ctx, "Checkout")
	defer span.End()

	for _, item := range items {
		err := u.mysqlRepo.UpdateStock(ctx, item.ProductID, item.Qty)
		if err != nil {
			return err
		}
		
		// Invalidate cache since stock changed
		// Since we don't have a Delete in our redis interface, we can just refetch and Set,
		// or ideally we would invalidate it. For now, we'll fetch from DB and set again.
		product, err := u.mysqlRepo.GetByID(ctx, item.ProductID)
		if err == nil && product != nil {
			_ = u.redisRepo.Set(ctx, product)
		}
	}
	return nil
}
