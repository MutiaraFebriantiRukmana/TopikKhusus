package repository

import (
	"context"
	"database/sql"
	"omnistore/internal/domain"
	"sync"
)

var (
	mockMu       sync.Mutex
	mockProducts = map[int]*domain.Product{
		1: {ID: 1, Name: "Sony WH-1000XM5 Wireless Noise Cancelling Headphones", Description: "Headphone over-ear nirkabel premium...", Price: 349.99, Stock: 45},
		2: {ID: 2, Name: "Apple MacBook Pro M3 14-inch", Price: 1599.00, Stock: 12},
		3: {ID: 3, Name: "Samsung Galaxy S24 Ultra", Price: 1299.00, Stock: 30},
		4: {ID: 4, Name: "Keychron Q1 Pro Mechanical Keyboard", Price: 199.00, Stock: 15},
		5: {ID: 5, Name: "Logitech MX Master 3S", Price: 99.99, Stock: 50},
		6: {ID: 6, Name: "Nintendo Switch OLED", Price: 349.99, Stock: 20},
		7: {ID: 7, Name: "DJI Mini 4 Pro Drone", Price: 759.00, Stock: 8},
		8: {ID: 8, Name: "LG UltraGear 27 inch Gaming Monitor", Price: 399.99, Stock: 25},
	}
)

type mysqlRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) domain.ProductMySQLRepository {
	return &mysqlRepository{db: db}
}

func (m *mysqlRepository) GetByID(ctx context.Context, id int) (*domain.Product, error) {
	if m.db == nil {
		mockMu.Lock()
		defer mockMu.Unlock()
		if p, ok := mockProducts[id]; ok {
			// Return a copy
			cp := *p
			return &cp, nil
		}
		return nil, nil
	}
	
	row := m.db.QueryRowContext(ctx, "SELECT id, name, description, price, stock, created_at FROM products WHERE id = ?", id)
	
	var p domain.Product
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &p, nil
}

func (m *mysqlRepository) UpdateStock(ctx context.Context, id int, qty int) error {
	if m.db == nil {
		mockMu.Lock()
		defer mockMu.Unlock()
		if p, ok := mockProducts[id]; ok {
			if p.Stock >= qty {
				p.Stock -= qty
			}
		}
		return nil
	}

	_, err := m.db.ExecContext(ctx, "UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?", qty, id, qty)
	return err
}

func (m *mysqlRepository) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	if m.db == nil {
		mockMu.Lock()
		defer mockMu.Unlock()
		var res []domain.Product
		// Return all from map
		for i := 1; i <= 8; i++ {
			if p, ok := mockProducts[i]; ok {
				res = append(res, *p)
			}
		}
		return res, nil
	}

	rows, err := m.db.QueryContext(ctx, "SELECT id, name, description, price, stock, created_at FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
