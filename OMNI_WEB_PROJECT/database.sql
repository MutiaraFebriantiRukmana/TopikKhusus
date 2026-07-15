-- MySQL Database Schema untuk OmniStore

CREATE DATABASE IF NOT EXISTS omnistore;
USE omnistore;

CREATE TABLE IF NOT EXISTS products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert Dummy Data for demonstration
INSERT INTO products (name, description, price, stock) VALUES
('Sony WH-1000XM5 Wireless Noise Cancelling Headphones', 'Headphone over-ear nirkabel premium dengan fitur noise cancelling terdepan di industri.', 349.99, 45),
('Apple MacBook Pro M3 14-inch', 'Laptop bertenaga dengan chip M3 pro, layar Liquid Retina XDR, dan baterai super awet.', 1599.00, 12),
('Samsung Galaxy S24 Ultra', 'Smartphone flagship dengan kamera 200MP, S Pen bawaan, dan fitur Galaxy AI.', 1299.00, 30),
('Keychron Q1 Pro Mechanical Keyboard', 'Keyboard mekanis custom nirkabel dengan material full aluminium CNC.', 199.00, 15),
('Logitech MX Master 3S', 'Mouse nirkabel presisi tinggi dengan scroll wheel magnetik ultra-cepat. Ergonomis untuk bekerja seharian.', 99.99, 50),
('Nintendo Switch OLED', 'Konsol game hybrid dengan layar OLED 7 inci yang cerah. Mainkan game favorit Anda di mana saja.', 349.99, 20),
('DJI Mini 4 Pro Drone', 'Drone lipat ringan di bawah 250g dengan perekaman video 4K/60fps HDR dan sensor halangan omnidirectional.', 759.00, 8),
('LG UltraGear 27 inch Gaming Monitor', 'Monitor gaming Nano IPS 1ms dengan refresh rate 165Hz. Akurasi warna memukau untuk gamer hardcore.', 399.99, 25);
