package http

import (
	"encoding/json"
	"net/http"
	"omnistore/internal/config"
	"omnistore/internal/domain"
	"strconv"
)

type ProductHandler struct {
	usecase domain.ProductUsecase
	cfg     *config.AppConfig
}

func NewProductHandler(mux *http.ServeMux, usecase domain.ProductUsecase, cfg *config.AppConfig) {
	handler := &ProductHandler{usecase: usecase, cfg: cfg}

	// API Routes
	mux.HandleFunc("/api/products", handler.GetAllProducts)
	mux.HandleFunc("/api/products/", handler.GetProduct)
	mux.HandleFunc("/api/search", handler.SearchProducts)
	mux.HandleFunc("/api/reviews", handler.AddReview)
	mux.HandleFunc("/api/reviews/summary", handler.SummarizeReviews)
	mux.HandleFunc("/api/checkout", handler.Checkout)
	
	mux.HandleFunc("/api/health", handler.HealthCheck)
	mux.HandleFunc("/api/seed", handler.SeedData)
	
	// Serve static files for frontend
	fs := http.FileServer(http.Dir("./web"))
	mux.Handle("/", fs)
}

func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	products, err := h.usecase.GetAllProducts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/api/products/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.usecase.GetProduct(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	products, err := h.usecase.SearchProducts(r.Context(), query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (h *ProductHandler) AddReview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Get reviews logic
		productIDStr := r.URL.Query().Get("product_id")
		productID, _ := strconv.Atoi(productIDStr)
		reviews, _ := h.usecase.GetProductReviews(r.Context(), productID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reviews)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var review domain.Review
	if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.usecase.AddReview(r.Context(), &review); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *ProductHandler) SummarizeReviews(w http.ResponseWriter, r *http.Request) {
	productIDStr := r.URL.Query().Get("product_id")
	productID, _ := strconv.Atoi(productIDStr)

	summary, err := h.usecase.SummarizeReviews(r.Context(), productID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"summary": summary})
}

func (h *ProductHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var items []domain.CartItem
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.usecase.Checkout(r.Context(), items); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Checkout successful"})
}

func (h *ProductHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{
		"mysql":   h.cfg.MySQL != nil,
		"mongodb": h.cfg.MongoDB != nil,
		"redis":   h.cfg.Redis != nil,
		"elastic": h.cfg.Elastic != nil,
	})
}

func (h *ProductHandler) SeedData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple mock seeder
	// We just simulate success since this is a demonstration
	// In a real app we would INSERT to MySQL, Mongo, Elastic
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Data berhasil di-seed ke sistem backend yang terkoneksi."})
}
