package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (s *Server) cartHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "cart.html")
}

func (s *Server) cartHandlerOld(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Корзина - Спортивный магазин</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', sans-serif; background: linear-gradient(to bottom, #e3f2fd 0%, #ffffff 100%); min-height: 100vh; }
        
        .top-bar { background: linear-gradient(135deg, #42a5f5 0%, #1976d2 100%); color: white; padding: 12px 0; box-shadow: 0 2px 10px rgba(33,150,243,0.2); }
        .top-bar .container { max-width: 1200px; margin: 0 auto; padding: 0 20px; display: flex; justify-content: space-between; align-items: center; }
        .logo { font-size: 24px; font-weight: 700; }
        .user-menu a { color: white; text-decoration: none; }
        
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; padding: 30px 20px; background: white; border-radius: 20px; margin-bottom: 25px; box-shadow: 0 4px 20px rgba(33,150,243,0.1); border: 1px solid rgba(33,150,243,0.1); }
        .header h1 { font-size: 2.2em; color: #1976d2; }
        
        .nav { background: white; padding: 15px; border-radius: 15px; margin-bottom: 25px; text-align: center; box-shadow: 0 2px 15px rgba(33,150,243,0.08); border: 1px solid rgba(33,150,243,0.1); }
        .nav a { color: #1976d2; text-decoration: none; margin: 0 15px; padding: 10px 20px; border-radius: 10px; transition: all 0.3s; font-weight: 600; display: inline-block; }
        .nav a:hover { background: #e3f2fd; }
        .nav a.active { background: linear-gradient(135deg, #42a5f5 0%, #1976d2 100%); color: white; }
        
        .cart-table { background: white; border-radius: 15px; padding: 30px; box-shadow: 0 2px 15px rgba(33,150,243,0.08); border: 1px solid rgba(33,150,243,0.1); }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 15px; text-align: left; border-bottom: 2px solid #e3f2fd; }
        th { background: linear-gradient(135deg, #e3f2fd 0%, #f8fbff 100%); font-weight: 700; color: #1976d2; }
        .btn { padding: 8px 16px; border: none; border-radius: 8px; cursor: pointer; margin: 2px; font-weight: 600; transition: all 0.3s; }
        .btn-danger { background: linear-gradient(135deg, #f44336 0%, #d32f2f 100%); color: white; }
        .btn-success { background: linear-gradient(135deg, #4caf50 0%, #388e3c 100%); color: white; }
        .btn:hover { transform: translateY(-2px); }
        .total { background: linear-gradient(135deg, #e3f2fd 0%, #f8fbff 100%); padding: 25px; margin-top: 20px; text-align: center; border-radius: 12px; }
        .total h3 { color: #1976d2; font-size: 1.5em; margin-bottom: 15px; }
        .checkout-btn { background: linear-gradient(135deg, #42a5f5 0%, #1976d2 100%); color: white; padding: 15px 40px; border: none; border-radius: 12px; font-size: 18px; cursor: pointer; font-weight: 600; transition: all 0.3s; }
        .checkout-btn:hover { transform: translateY(-2px); box-shadow: 0 8px 20px rgba(33,150,243,0.3); }
        .notification { position: fixed; top: 20px; right: 20px; background: linear-gradient(135deg, #4caf50 0%, #388e3c 100%); color: white; padding: 16px 24px; border-radius: 12px; box-shadow: 0 6px 20px rgba(76,175,80,0.3); z-index: 1000; transform: translateX(400px); transition: all 0.3s; font-weight: 600; }
        .notification.show { transform: translateX(0); }
        .notification.error { background: linear-gradient(135deg, #f44336 0%, #d32f2f 100%); box-shadow: 0 6px 20px rgba(244,67,54,0.3); }
        .notification .close { float: right; margin-left: 15px; cursor: pointer; }
        .empty-cart { text-align: center; padding: 60px 20px; color: #1976d2; }
        .empty-cart-icon { font-size: 80px; margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="top-bar">
        <div class="container">
            <div class="logo">🛒 Корзина</div>
            <div class="user-menu"><a href="/logout">🚺 Выйти</a></div>
        </div>
    </div>
    
    <div class="container">
        <div class="header">
            <h1>🛒 Ваша корзина</h1>
        </div>
        
        <div class="nav">
            <a href="/">🏠 Главная</a>
            <a href="/products">📦 Каталог</a>
            <a href="/cart" class="active">🛒 Корзина</a>
            <a href="/orders">📋 Заказы</a>
        </div>
        
        <div class="cart-table">
            <table>
                <thead>
                    <tr><th>Товар</th><th>Цена</th><th>Количество</th><th>Сумма</th><th>Действия</th></tr>
                </thead>
                <tbody id="cartBody">
                    <tr><td colspan="5" style="text-align:center; padding: 40px; color: #1976d2;">⏳ Загрузка...</td></tr>
                </tbody>
            </table>
            <div class="total" id="totalSection" style="display:none;">
                <div style="margin-bottom: 20px;">
                    <input type="text" id="promoInput" placeholder="🎫 Введите промокод" style="padding: 12px; border: 2px solid #e3f2fd; border-radius: 10px; width: 60%; margin-right: 10px;">
                    <button onclick="applyPromo()" style="padding: 12px 24px; background: linear-gradient(135deg, #ff9800 0%, #f57c00 100%); color: white; border: none; border-radius: 10px; cursor: pointer; font-weight: 600;">✅ Применить</button>
                </div>
                <div id="discountInfo" style="display:none; background: #e8f5e9; padding: 12px; border-radius: 8px; margin-bottom: 15px; color: #2e7d32; font-weight: 600;"></div>
                <h3>💰 Общая сумма: <span id="totalPrice">0</span> ₽</h3>
                <div id="finalPrice" style="display:none; font-size: 24px; color: #4caf50; font-weight: 700; margin: 10px 0;">Итого со скидкой: <span id="finalPriceValue">0</span> ₽</div>
                <button class="checkout-btn" onclick="checkout()">✨ Оформить заказ</button>
                <div style="margin-top: 15px; font-size: 12px; color: #64b5f6;">🎫 Доступные промокоды: SPORT10, SALE20, VIP30</div>
            </div>
        </div>
    </div>
    
    <script>
        function loadCart() {
            fetch('/api/cart')
                .then(response => response.json())
                .then(items => {
                    const tbody = document.getElementById('cartBody');
                    tbody.innerHTML = '';
                    let total = 0;
                    
                    if(items.length === 0) {
                        tbody.innerHTML = '<tr><td colspan="5"><div class="empty-cart"><div class="empty-cart-icon">🛒</div><h3>Корзина пуста</h3><p>Добавьте товары из каталога</p></div></td></tr>';
                        document.getElementById('totalSection').style.display = 'none';
                        return;
                    }
                    document.getElementById('totalSection').style.display = 'block';
                    
                    items.forEach(item => {
                        const itemTotal = item.price * item.quantity;
                        total += itemTotal;
                        const row = tbody.insertRow();
                        row.innerHTML = ` + "`" + `
                            <td><strong>${item.name}</strong></td>
                            <td>${item.price.toLocaleString()} ₽</td>
                            <td>
                                <button class="btn btn-danger" onclick="updateQuantity(${item.id}, ${item.quantity - 1})">-</button>
                                ${item.quantity}
                                <button class="btn btn-success" onclick="updateQuantity(${item.id}, ${item.quantity + 1})">+</button>
                            </td>
                            <td>${itemTotal.toLocaleString()} ₽</td>
                            <td><button class="btn btn-danger" onclick="removeFromCart(${item.id})">Удалить</button></td>
                        ` + "`" + `;
                    });
                    
                    document.getElementById('totalPrice').textContent = total.toLocaleString();
                });
        }

        function updateQuantity(id, newQuantity) {
            if(newQuantity <= 0) {
                removeFromCart(id);
                return;
            }
            
            fetch('/api/cart/update', {
                method: 'POST',
                headers: {'Content-Type': 'application/x-www-form-urlencoded'},
                body: ` + "`" + `id=${id}&quantity=${newQuantity}` + "`" + `
            }).then(() => loadCart());
        }

        function removeFromCart(id) {
            fetch(` + "`" + `/api/cart/remove/${id}` + "`" + `, {method: 'DELETE'})
                .then(() => loadCart());
        }

        function showNotification(message, isError) {
            var notification = document.createElement('div');
            notification.className = 'notification' + (isError ? ' error' : '');
            notification.innerHTML = message + ' <span class="close" onclick="this.parentElement.remove()">×</span>';
            document.body.appendChild(notification);
            
            setTimeout(function() { notification.classList.add('show'); }, 100);
            setTimeout(function() {
                notification.classList.remove('show');
                setTimeout(function() { notification.remove(); }, 300);
            }, 3000);
        }
        
        var currentDiscount = 0;
        var appliedPromo = '';
        
        function applyPromo() {
            const code = document.getElementById('promoInput').value.trim();
            if(!code) return;
            
            fetch('/api/promo/check', {
                method: 'POST',
                headers: {'Content-Type': 'application/x-www-form-urlencoded'},
                body: 'code=' + code
            })
            .then(response => {
                if(!response.ok) throw new Error('Invalid promo');
                return response.json();
            })
            .then(promo => {
                currentDiscount = promo.discount;
                appliedPromo = promo.code;
                document.getElementById('discountInfo').style.display = 'block';
                document.getElementById('discountInfo').textContent = '✅ Промокод "' + promo.code + '" применен! Скидка: ' + promo.discount + '%';
                updateTotal();
                showNotification('🎉 Промокод применен!', false);
            })
            .catch(() => {
                showNotification('❌ Неверный промокод', true);
            });
        }
        
        function updateTotal() {
            const totalElement = document.getElementById('totalPrice');
            const total = parseFloat(totalElement.textContent.replace(/\s/g, ''));
            
            if(currentDiscount > 0) {
                const discounted = total * (1 - currentDiscount / 100);
                document.getElementById('finalPrice').style.display = 'block';
                document.getElementById('finalPriceValue').textContent = Math.round(discounted).toLocaleString();
            } else {
                document.getElementById('finalPrice').style.display = 'none';
            }
        }
        
        function checkout() {
            var msg = appliedPromo ? 'Оформить заказ со скидкой ' + currentDiscount + '%?' : 'Оформить заказ?';
            if(confirm(msg)) {
                fetch('/api/cart/checkout', {method: 'POST'})
                    .then(() => {
                        showNotification('🎉 Заказ успешно оформлен!', false);
                        currentDiscount = 0;
                        appliedPromo = '';
                        loadCart();
                    })
                    .catch(function() { showNotification('Ошибка оформления заказа', true); });
            }
        }

        loadCart();
    </script>
</body>
</html>`
	
	data := struct{ Username string }{Username: session.Username}
	t, _ := template.New("cart").Parse(tmpl)
	t.Execute(w, data)
}

func (s *Server) addToCart(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	productID, _ := strconv.Atoi(r.FormValue("product_id"))

	// Проверяем наличие товара
	var stock int
	err := s.db.QueryRow("SELECT stock FROM products WHERE id = ?", productID).Scan(&stock)
	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	
	if stock < 1 {
		http.Error(w, "Out of stock", http.StatusBadRequest)
		return
	}

	// Проверяем есть ли уже товар в корзине
	var existingID, existingQty int
	err = s.db.QueryRow("SELECT id, quantity FROM cart WHERE user_id = ? AND product_id = ?", 
		session.UserID, productID).Scan(&existingID, &existingQty)
	
	if err == nil {
		// Товар уже в корзине - увеличиваем количество
		s.db.Exec("UPDATE cart SET quantity = quantity + 1 WHERE id = ?", existingID)
	} else {
		// Добавляем новый товар в корзину
		s.db.Exec("INSERT INTO cart (user_id, product_id, quantity) VALUES (?, ?, 1)",
			session.UserID, productID)
	}

	w.Write([]byte("Added to cart"))
}

func (s *Server) getCart(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	
	rows, err := s.db.Query(`
		SELECT c.id, c.product_id, c.quantity, p.name, p.price 
		FROM cart c 
		JOIN products p ON c.product_id = p.id 
		WHERE c.user_id = ? 
		ORDER BY c.added_at DESC`, session.UserID)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []CartItem
	for rows.Next() {
		var item CartItem
		rows.Scan(&item.ID, &item.ProductID, &item.Quantity, &item.Name, &item.Price)
		items = append(items, item)
	}

	if items == nil {
		items = []CartItem{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (s *Server) updateCartQuantity(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	newQuantity, _ := strconv.Atoi(r.FormValue("quantity"))

	s.db.Exec("UPDATE cart SET quantity = ? WHERE id = ?", newQuantity, id)
	w.Write([]byte("Updated"))
}

func (s *Server) removeFromCart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	s.db.Exec("DELETE FROM cart WHERE id = ?", id)
	w.Write([]byte("Removed"))
}

func (s *Server) checkoutCart(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	// Получаем все товары из корзины
	rows, err := s.db.Query(`
		SELECT c.product_id, c.quantity, p.price 
		FROM cart c 
		JOIN products p ON c.product_id = p.id 
		WHERE c.user_id = ?`, session.UserID)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	
	orderCount := 0
	// Создаем заказы из корзины
	for rows.Next() {
		var productID, quantity int
		var price float64
		err := rows.Scan(&productID, &quantity, &price)
		if err != nil {
			continue
		}
		
		totalPrice := price * float64(quantity)
		_, err = s.db.Exec("INSERT INTO orders (user_id, product_id, quantity, total_price, status) VALUES (?, ?, ?, ?, 'completed')",
			session.UserID, productID, quantity, totalPrice)
		if err == nil {
			orderCount++
			// Уменьшаем количество на складе
			s.db.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", quantity, productID)
		}
	}
	
	if orderCount == 0 {
		http.Error(w, "No items in cart", http.StatusBadRequest)
		return
	}
	
	// Очищаем корзину
	s.db.Exec("DELETE FROM cart WHERE user_id = ?", session.UserID)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Order completed"))
}