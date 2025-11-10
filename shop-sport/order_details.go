package main

import (
	"encoding/json"
	"net/http"
)

type OrderDetail struct {
	ID          int     `json:"id"`
	UserID      int     `json:"user_id"`
	Username    string  `json:"username"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
	Status      string  `json:"status"`
	OrderDate   string  `json:"order_date"`
}

func (s *Server) getOrdersWithDetails(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	
	var query string
	var args []interface{}
	
	if session.Role == "admin" {
		query = `
			SELECT o.id, o.user_id, u.username, o.product_id, p.name, 
			       o.quantity, o.total_price, o.status, o.order_date
			FROM orders o
			JOIN users u ON o.user_id = u.id
			JOIN products p ON o.product_id = p.id
			ORDER BY o.order_date DESC`
	} else {
		query = `
			SELECT o.id, o.user_id, u.username, o.product_id, p.name, 
			       o.quantity, o.total_price, o.status, o.order_date
			FROM orders o
			JOIN users u ON o.user_id = u.id
			JOIN products p ON o.product_id = p.id
			WHERE o.user_id = ?
			ORDER BY o.order_date DESC`
		args = append(args, session.UserID)
	}
	
	rows, err := s.db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var orders []OrderDetail
	for rows.Next() {
		var o OrderDetail
		err := rows.Scan(&o.ID, &o.UserID, &o.Username, &o.ProductID, &o.ProductName, 
			&o.Quantity, &o.TotalPrice, &o.Status, &o.OrderDate)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}

	if orders == nil {
		orders = []OrderDetail{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}