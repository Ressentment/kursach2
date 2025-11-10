package main

import (
	"database/sql"
	"fmt"
	"log"
	_ "modernc.org/sqlite"
)

func debugDB() {
	db, err := sql.Open("sqlite", "./shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Проверяем пользователей
	rows, err := db.Query("SELECT id, username, email, password, role FROM users")
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer rows.Close()

	fmt.Println("Пользователи в базе:")
	for rows.Next() {
		var id int
		var username, email, password, role string
		rows.Scan(&id, &username, &email, &password, &role)
		fmt.Printf("ID: %d, Username: %s, Email: %s, Password: %s, Role: %s\n", id, username, email, password, role)
	}
}