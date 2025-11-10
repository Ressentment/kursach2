package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Инициализация базы данных
	db := initDB()
	defer db.Close()

	// Создание сервера
	server := &Server{db: db}

	// Настройка маршрутов
	r := mux.NewRouter()

	// Авторизация
	r.HandleFunc("/login", server.loginHandler).Methods("GET", "POST")
	r.HandleFunc("/register", server.registerHandler).Methods("GET", "POST")
	r.HandleFunc("/logout", server.logoutHandler).Methods("GET")

	// Веб-страницы (требуют авторизации)
	r.HandleFunc("/", requireAuth(server.homeHandler)).Methods("GET")
	r.HandleFunc("/products", requireAuth(server.productsHandler)).Methods("GET")
	r.HandleFunc("/cart", requireAuth(server.cartHandler)).Methods("GET")
	r.HandleFunc("/orders", requireAuth(server.ordersHandler)).Methods("GET")
	r.HandleFunc("/users", requireAdmin(server.usersHandler)).Methods("GET")
	r.HandleFunc("/admin", requireAdmin(server.adminHandler)).Methods("GET")

	// API endpoints
	r.HandleFunc("/api/products", server.getProducts).Methods("GET")
	r.HandleFunc("/api/users", requireAdmin(server.getUsers)).Methods("GET")
	r.HandleFunc("/api/orders", requireAuth(server.getOrders)).Methods("GET")
	r.HandleFunc("/api/promo/check", requireAuth(server.checkPromoCode)).Methods("POST")

	// Корзина API
	r.HandleFunc("/api/cart", requireAuth(server.getCart)).Methods("GET")
	r.HandleFunc("/api/cart/add", requireAuth(server.addToCart)).Methods("POST")
	r.HandleFunc("/api/cart/update", requireAuth(server.updateCartQuantity)).Methods("POST")
	r.HandleFunc("/api/cart/remove/{id}", requireAuth(server.removeFromCart)).Methods("DELETE")
	r.HandleFunc("/api/cart/checkout", requireAuth(server.checkoutCart)).Methods("POST")

	// Админские API
	r.HandleFunc("/api/admin/products", requireAdmin(server.addProduct)).Methods("POST")
	r.HandleFunc("/api/admin/products/{id}", requireAdmin(server.updateProduct)).Methods("PUT")
	r.HandleFunc("/api/admin/products/{id}", requireAdmin(server.deleteProduct)).Methods("DELETE")

	// Запуск сервера
	log.Println("🚀 Сервер запущен на http://localhost:8091")
	log.Println("📊 База данных: SQLite (shop.db)")
	log.Fatal(http.ListenAndServe(":8091", r))
}
