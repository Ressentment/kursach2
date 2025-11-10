package main

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (s *Server) addProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(10 << 20) // 10 MB

	name := r.FormValue("name")
	description := r.FormValue("description")
	category := r.FormValue("category")
	price, _ := strconv.ParseFloat(r.FormValue("price"), 64)
	stock, _ := strconv.Atoi(r.FormValue("stock"))
	imageURL := r.FormValue("image_url")

	_, err := s.db.Exec("INSERT INTO products (name, description, category, price, stock, image_url) VALUES (?, ?, ?, ?, ?, ?)",
		name, description, category, price, stock, imageURL)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Product added successfully"))
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	productID := vars["id"]

	price, _ := strconv.ParseFloat(r.FormValue("price"), 64)
	stock, _ := strconv.Atoi(r.FormValue("stock"))

	_, err := s.db.Exec("UPDATE products SET price = ?, stock = ? WHERE id = ?",
		price, stock, productID)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("Product updated successfully"))
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	productID := vars["id"]

	_, err := s.db.Exec("DELETE FROM products WHERE id = ?", productID)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("Product deleted successfully"))
}

func (s *Server) userCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	productID, _ := strconv.Atoi(r.FormValue("product_id"))
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))

	// Проверяем наличие товара
	var price float64
	var stock int
	err := s.db.QueryRow("SELECT price, stock FROM products WHERE id = ?", productID).Scan(&price, &stock)
	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	if stock < quantity {
		http.Error(w, "Not enough stock", http.StatusBadRequest)
		return
	}

	totalPrice := price * float64(quantity)

	// Создаем заказ
	_, err = s.db.Exec("INSERT INTO orders (user_id, product_id, quantity, total_price) VALUES (?, ?, ?, ?)",
		session.UserID, productID, quantity, totalPrice)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Обновляем количество товара
	_, err = s.db.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", quantity, productID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Order created successfully"))
}