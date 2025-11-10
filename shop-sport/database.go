package main

import (
	"database/sql"
	"log"
	_ "modernc.org/sqlite"
)

func initDB() *sql.DB {
	db, err := sql.Open("sqlite", "./shop.db")
	if err != nil {
		log.Fatal(err)
	}

	createProductsTable := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		category TEXT NOT NULL,
		stock INTEGER DEFAULT 0,
		image_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		full_name TEXT,
		phone TEXT,
		address TEXT,
		role TEXT DEFAULT 'user',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	createOrdersTable := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		total_price REAL NOT NULL,
		status TEXT DEFAULT 'pending',
		order_date DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users (id),
		FOREIGN KEY (product_id) REFERENCES products (id)
	);`

	createCartTable := `
	CREATE TABLE IF NOT EXISTS cart (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 1,
		added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users (id),
		FOREIGN KEY (product_id) REFERENCES products (id)
	);`

	if _, err := db.Exec(createProductsTable); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(createUsersTable); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(createOrdersTable); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(createCartTable); err != nil {
		log.Fatal(err)
	}

	db.Exec("ALTER TABLE users ADD COLUMN role TEXT DEFAULT 'user'")
	db.Exec("ALTER TABLE products ADD COLUMN image_url TEXT")

	insertTestData(db)

	return db
}

func insertTestData(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE username IN ('admin', 'user')").Scan(&count)

	if count == 0 {
		db.Exec("INSERT INTO users (username, email, password, full_name, phone, role) VALUES (?, ?, ?, ?, ?, ?)",
			"admin", "admin@shop.ru", "admin123", "Администратор", "+7-999-123-45-67", "admin")

		db.Exec("INSERT INTO users (username, email, password, full_name, phone, role) VALUES (?, ?, ?, ?, ?, ?)",
			"user", "user@shop.ru", "user123", "Пользователь", "+7-999-987-65-43", "user")
	}

	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count == 0 {
		products := []struct {
			name, description, category, imageURL string
			price                                 float64
			stock                                 int
		}{
			{"Футбольный мяч Nike", "Профессиональный футбольный мяч", "Футбол", "https://images.unsplash.com/photo-1614632537423-1e6c2e7e0aab?w=500", 2500, 15},
			{"Баскетбольный мяч Spalding", "Официальный мяч NBA", "Баскетбол", "https://images.unsplash.com/photo-1546519638-68e109498ffc?w=500", 3200, 12},
			{"Теннисная ракетка Wilson", "Профессиональная ракетка", "Теннис", "https://images.unsplash.com/photo-1617083278968-e6ee43f9b0e0?w=500", 8500, 8},
			{"Гантели 10 кг", "Набор разборных гантелей", "Фитнес", "https://images.unsplash.com/photo-1517836357463-d25dfeac3438?w=500", 4500, 20},
			{"Велосипед горный", "Горный велосипед 21 скорость", "Велоспорт", "https://images.unsplash.com/photo-1576435728678-68d0fbf94e91?w=500", 25000, 5},
		}

		for _, p := range products {
			db.Exec("INSERT INTO products (name, description, category, price, stock, image_url) VALUES (?, ?, ?, ?, ?, ?)",
				p.name, p.description, p.category, p.price, p.stock, p.imageURL)
		}
	}
}
