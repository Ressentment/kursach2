package main

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
)

type Server struct {
	db *sql.DB
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.ServeFile(w, r, "home_new.html")
}

func (s *Server) homeHandlerOld(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Спортивный инвентарь - Интернет магазин</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; color: white; margin-bottom: 40px; }
        .header h1 { font-size: 3em; margin-bottom: 10px; text-shadow: 2px 2px 4px rgba(0,0,0,0.3); }
        .header p { font-size: 1.2em; opacity: 0.9; }
        .nav { background: rgba(255,255,255,0.1); backdrop-filter: blur(10px); padding: 15px; border-radius: 15px; margin-bottom: 30px; text-align: center; }
        .nav a { color: white; text-decoration: none; margin: 0 15px; padding: 10px 20px; border-radius: 25px; transition: all 0.3s; font-weight: 500; }
        .nav a:hover, .nav a.active { background: rgba(255,255,255,0.2); transform: translateY(-2px); }
        .products { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 25px; }
        .product { background: white; border-radius: 15px; padding: 20px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); transition: transform 0.3s, box-shadow 0.3s; }
        .product:hover { transform: translateY(-5px); box-shadow: 0 20px 40px rgba(0,0,0,0.15); }
        .product h3 { color: #2c3e50; margin-bottom: 10px; font-size: 1.3em; }
        .product p { color: #666; margin-bottom: 8px; line-height: 1.5; }
        .category { background: #3498db; color: white; padding: 4px 12px; border-radius: 20px; font-size: 0.8em; display: inline-block; margin-bottom: 10px; }
        .price { font-size: 1.5em; font-weight: bold; color: #e74c3c; margin: 15px 0; }
        .stock { color: #27ae60; font-weight: 500; }
        .buy-btn { background: #27ae60; color: white; border: none; padding: 10px 20px; border-radius: 25px; cursor: pointer; font-weight: bold; transition: all 0.3s; width: 100%; margin-top: 15px; }
        .buy-btn:hover { background: #219a52; transform: translateY(-2px); }
        .loading { text-align: center; color: white; font-size: 1.2em; margin: 50px 0; }
        .notification { position: fixed; top: 20px; right: 20px; background: #27ae60; color: white; padding: 15px 25px; border-radius: 10px; box-shadow: 0 5px 15px rgba(0,0,0,0.3); z-index: 1000; transform: translateX(400px); transition: all 0.3s ease; }
        .notification.show { transform: translateX(0); }
        .notification.error { background: #e74c3c; }
        .notification .close { float: right; margin-left: 15px; cursor: pointer; font-weight: bold; }
        .categories-section { background: white; padding: 20px; border-radius: 15px; margin-bottom: 20px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .categories-title { font-size: 24px; font-weight: bold; color: #2c3e50; margin-bottom: 15px; }
        .categories-scroll { display: flex; gap: 15px; overflow-x: auto; padding: 10px 0; scrollbar-width: thin; }
        .categories-scroll::-webkit-scrollbar { height: 6px; }
        .categories-scroll::-webkit-scrollbar-track { background: #f1f1f1; border-radius: 10px; }
        .categories-scroll::-webkit-scrollbar-thumb { background: #888; border-radius: 10px; }
        .category-item { min-width: 140px; background: #f8f9fa; padding: 20px 15px; border-radius: 12px; text-align: center; cursor: pointer; transition: all 0.3s; border: 2px solid transparent; }
        .category-item:hover { background: #e9ecef; transform: translateY(-3px); border-color: #667eea; }
        .category-item.active { background: #667eea; color: white; border-color: #667eea; }
        .category-icon { font-size: 36px; margin-bottom: 8px; }
        .category-name { font-size: 13px; font-weight: 600; line-height: 1.3; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🏆 Спортивный магазин</h1>
            <p>Всё для спорта и активного образа жизни • 280+ товаров • 18 категорий</p>
        </div>
        <div class="user-info" style="background: rgba(255,255,255,0.1); color: white; padding: 10px 20px; border-radius: 10px; margin-bottom: 20px; text-align: center;">
            Добро пожаловать, {{.Username}}! | <a href="/logout" style="color: white;">Выйти</a>
        </div>
        <div class="nav">
            <a href="/" class="active">🏠 Главная</a>
            <a href="/products">📦 Товары</a>
            <a href="/cart">🛒 Корзина</a>
            <a href="/orders">📋 Мои заказы</a>
            {{if eq .Role "admin"}}
                <a href="/users">👥 Пользователи</a>
                <a href="/admin">⚙️ Админ</a>
            {{end}}
        </div>
        <div class="categories-section">
            <div class="categories-title">🎯 Категории товаров</div>
            <div class="categories-scroll" id="categoriesScroll"></div>
        </div>
        <div style="background: white; padding: 20px; border-radius: 15px; margin-bottom: 20px; box-shadow: 0 5px 15px rgba(0,0,0,0.1);">
            <input type="text" id="searchInput" placeholder="🔍 Поиск товаров..." style="width: 100%; padding: 12px 20px; border: 2px solid #ddd; border-radius: 25px; font-size: 16px;">
        </div>
        <div class="loading" id="loading">Загрузка товаров...</div>
        <div class="products" id="products" style="display:none;"></div>
    </div>
    
    <script>
        var allProducts = [];
        var categories = new Set();
        
        fetch('/api/products')
            .then(response => response.json())
            .then(products => {
                allProducts = products;
                document.getElementById('loading').style.display = 'none';
                
                // Собираем категории
                products.forEach(p => categories.add(p.category));
                var categoryFilter = document.getElementById('categoryFilter');
                categories.forEach(cat => {
                    var option = document.createElement('option');
                    option.value = cat;
                    option.textContent = cat;
                    categoryFilter.appendChild(option);
                });
                
                displayProducts(products);
            })
            .catch(err => {
                document.getElementById('loading').innerHTML = '❌ Ошибка загрузки товаров';
            });
            
        function displayProducts(products) {
            const container = document.getElementById('products');
            container.style.display = 'grid';
            container.innerHTML = '';
            
            if(products.length === 0) {
                container.innerHTML = '<div style="grid-column: 1/-1; text-align: center; color: white; font-size: 18px;">Товары не найдены</div>';
                return;
            }
            
            products.forEach(product => {
                const div = document.createElement('div');
                div.className = 'product';
                div.innerHTML = ` + "`" + `
                    <span class="category">${product.category}</span>
                    <h3>${product.name}</h3>
                    <p>${product.description}</p>
                    <div class="price">${product.price.toLocaleString()} ₽</div>
                    <p class="stock">✅ В наличии: ${product.stock} шт.</p>
                    <button class="buy-btn" onclick="addToCart(${product.id})">🛒 Купить</button>
                ` + "`" + `;
                container.appendChild(div);
            });
        }
        
        function filterProducts() {
            var searchText = document.getElementById('searchInput').value.toLowerCase();
            var selectedCategory = document.getElementById('categoryFilter').value;
            
            var filtered = allProducts.filter(function(product) {
                var matchSearch = product.name.toLowerCase().indexOf(searchText) !== -1 || 
                                 product.description.toLowerCase().indexOf(searchText) !== -1;
                var matchCategory = !selectedCategory || product.category === selectedCategory;
                return matchSearch && matchCategory;
            });
            
            displayProducts(filtered);
        }
        
        document.getElementById('searchInput').addEventListener('input', filterProducts);
        document.getElementById('categoryFilter').addEventListener('change', filterProducts);
        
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
        
        function addToCart(id) {
            fetch('/api/cart/add', {
                method: 'POST',
                headers: {'Content-Type': 'application/x-www-form-urlencoded'},
                body: ` + "`" + `product_id=${id}` + "`" + `
            })
            .then(response => {
                if(response.ok) {
                    showNotification('🎉 Заказ создан!', false);
                } else {
                    showNotification('Ошибка добавления в корзину', true);
                }
            })
            .catch(function(err) { showNotification('Ошибка: ' + err.message, true); });
        }
    </script>
</body>
</html>`

	data := struct{ Username, Role string }{Username: session.Username, Role: session.Role}
	t, _ := template.New("home").Parse(tmpl)
	t.Execute(w, data)
}

func (s *Server) productsHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.ServeFile(w, r, "products_catalog.html")
}

func (s *Server) adminHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil || session.Role != "admin" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	http.ServeFile(w, r, "admin_panel.html")
}

func (s *Server) productsHandlerOld(w http.ResponseWriter, r *http.Request) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Товары - Спортивный инвентарь</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; color: white; margin-bottom: 40px; }
        .nav { background: rgba(255,255,255,0.1); backdrop-filter: blur(10px); padding: 15px; border-radius: 15px; margin-bottom: 30px; text-align: center; }
        .nav a { color: white; text-decoration: none; margin: 0 15px; padding: 10px 20px; border-radius: 25px; transition: all 0.3s; font-weight: 500; }
        .nav a:hover, .nav a.active { background: rgba(255,255,255,0.2); }
        .products-table { background: white; border-radius: 15px; padding: 20px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); overflow-x: auto; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f8f9fa; font-weight: 600; color: #2c3e50; }
        .price { color: #e74c3c; font-weight: bold; }
        .category { background: #3498db; color: white; padding: 4px 8px; border-radius: 12px; font-size: 0.8em; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📦 Каталог товаров</h1>
        </div>
        <div class="nav">
            <a href="/">🏠 Главная</a>
            <a href="/products" class="active">📦 Товары</a>
            <a href="/cart">🛒 Корзина</a>
            <a href="/orders">📋 Мои заказы</a>
        </div>
        <div style="background: white; padding: 15px; border-radius: 15px; margin-bottom: 20px; box-shadow: 0 5px 15px rgba(0,0,0,0.1);">
            <input type="text" id="searchInput" placeholder="🔍 Поиск товаров..." style="width: 70%; padding: 10px; border: 2px solid #ddd; border-radius: 25px; font-size: 16px; margin-right: 10px;">
            <select id="categoryFilter" style="padding: 10px; border: 2px solid #ddd; border-radius: 25px; font-size: 16px;">
                <option value="">Все категории</option>
            </select>
        </div>
        <div class="products-table">
            <table id="productsTable">
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Название</th>
                        <th>Описание</th>
                        <th>Категория</th>
                        <th>Цена</th>
                        <th>Склад</th>
                    </tr>
                </thead>
                <tbody id="productsBody">
                    <tr><td colspan="6" style="text-align:center;">Загрузка...</td></tr>
                </tbody>
            </table>
        </div>
    </div>
    
    <script>
        var allProducts = [];
        var categories = new Set();
        
        fetch('/api/products')
            .then(response => response.json())
            .then(products => {
                allProducts = products;
                
                // Собираем категории
                products.forEach(p => categories.add(p.category));
                var categoryFilter = document.getElementById('categoryFilter');
                categories.forEach(cat => {
                    var option = document.createElement('option');
                    option.value = cat;
                    option.textContent = cat;
                    categoryFilter.appendChild(option);
                });
                
                displayProducts(products);
            });
            
        function displayProducts(products) {
            const tbody = document.getElementById('productsBody');
            tbody.innerHTML = '';
            
            if(products.length === 0) {
                tbody.innerHTML = '<tr><td colspan="6" style="text-align:center;">Товары не найдены</td></tr>';
                return;
            }
            
            products.forEach(product => {
                const row = tbody.insertRow();
                row.innerHTML = ` + "`" + `
                    <td>${product.id}</td>
                    <td><strong>${product.name}</strong></td>
                    <td>${product.description}</td>
                    <td><span class="category">${product.category}</span></td>
                    <td class="price">${product.price.toLocaleString()} ₽</td>
                    <td>${product.stock} шт.</td>
                ` + "`" + `;
            });
        }
        
        function filterProducts() {
            var searchText = document.getElementById('searchInput').value.toLowerCase();
            var selectedCategory = document.getElementById('categoryFilter').value;
            
            var filtered = allProducts.filter(function(product) {
                var matchSearch = product.name.toLowerCase().indexOf(searchText) !== -1 || 
                                 product.description.toLowerCase().indexOf(searchText) !== -1;
                var matchCategory = !selectedCategory || product.category === selectedCategory;
                return matchSearch && matchCategory;
            });
            
            displayProducts(filtered);
        }
        
        document.getElementById('searchInput').addEventListener('input', filterProducts);
        document.getElementById('categoryFilter').addEventListener('change', filterProducts);
    </script>
</body>
</html>`

	t, _ := template.New("products").Parse(tmpl)
	t.Execute(w, nil)
}

func (s *Server) usersHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "users.html")
}

func (s *Server) usersHandlerOld(w http.ResponseWriter, r *http.Request) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Пользователи - Спортивный инвентарь</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; color: white; margin-bottom: 40px; }
        .nav { background: rgba(255,255,255,0.1); backdrop-filter: blur(10px); padding: 15px; border-radius: 15px; margin-bottom: 30px; text-align: center; }
        .nav a { color: white; text-decoration: none; margin: 0 15px; padding: 10px 20px; border-radius: 25px; transition: all 0.3s; font-weight: 500; }
        .nav a:hover, .nav a.active { background: rgba(255,255,255,0.2); }
        .users-table { background: white; border-radius: 15px; padding: 20px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); overflow-x: auto; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f8f9fa; font-weight: 600; color: #2c3e50; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>👥 Пользователи</h1>
        </div>
        <div class="nav">
            <a href="/">🏠 Главная</a>
            <a href="/products">📦 Товары</a>
            <a href="/users" class="active">👥 Пользователи</a>
            <a href="/orders">📋 Заказы</a>
            <a href="/admin">⚙️ Админ</a>
        </div>
        <div class="users-table">
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Логин</th>
                        <th>Email</th>
                        <th>Имя</th>
                        <th>Телефон</th>
                        <th>Дата регистрации</th>
                    </tr>
                </thead>
                <tbody id="usersBody">
                    <tr><td colspan="6" style="text-align:center;">Загрузка...</td></tr>
                </tbody>
            </table>
        </div>
    </div>
    
    <script>
        fetch('/api/users')
            .then(response => response.json())
            .then(users => {
                const tbody = document.getElementById('usersBody');
                tbody.innerHTML = '';
                users.forEach(user => {
                    const row = tbody.insertRow();
                    const date = new Date(user.created_at).toLocaleDateString('ru-RU');
                    row.innerHTML = ` + "`" + `
                        <td>${user.id}</td>
                        <td><strong>${user.username}</strong></td>
                        <td>${user.email}</td>
                        <td>${user.full_name || '-'}</td>
                        <td>${user.phone || '-'}</td>
                        <td>${date}</td>
                    ` + "`" + `;
                });
            });
    </script>
</body>
</html>`

	t, _ := template.New("users").Parse(tmpl)
	t.Execute(w, nil)
}

func (s *Server) ordersHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "orders.html")
}

func (s *Server) ordersHandlerOld(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Заказы - Спортивный магазин</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(to bottom, #e3f2fd 0%, #ffffff 100%); min-height: 100vh; }
        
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
        
        .orders-table { background: white; border-radius: 15px; padding: 30px; box-shadow: 0 2px 15px rgba(33,150,243,0.08); border: 1px solid rgba(33,150,243,0.1); overflow-x: auto; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 15px; text-align: left; border-bottom: 2px solid #e3f2fd; }
        th { background: linear-gradient(135deg, #e3f2fd 0%, #f8fbff 100%); font-weight: 700; color: #1976d2; }
        .status { padding: 6px 14px; border-radius: 15px; font-size: 0.8em; color: white; font-weight: 600; display: inline-block; }
        .status.pending { background: linear-gradient(135deg, #ff9800 0%, #f57c00 100%); }
        .status.completed { background: linear-gradient(135deg, #4caf50 0%, #388e3c 100%); }
        .price { color: #1976d2; font-weight: 700; font-size: 16px; }
    </style>
</head>
<body>
    <div class="top-bar">
        <div class="container">
            <div class="logo">📋 Заказы</div>
            <div class="user-menu"><a href="/logout">🚺 Выйти</a></div>
        </div>
    </div>
    
    <div class="container">
        <div class="header">
            <h1>📋 {{if eq .Role "admin"}}Все заказы{{else}}Мои заказы{{end}}</h1>
        </div>
        
        <div class="nav">
            <a href="/">🏠 Главная</a>
            <a href="/products">📦 Каталог</a>
            <a href="/cart">🛒 Корзина</a>
            <a href="/orders" class="active">📋 Заказы</a>
            {{if eq .Role "admin"}}
                <a href="/admin">⚙️ Админ</a>
            {{end}}
        </div>
        
        <div class="orders-table">
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Пользователь</th>
                        <th>Товар</th>
                        <th>Количество</th>
                        <th>Сумма</th>
                        <th>Статус</th>
                        <th>Дата</th>
                    </tr>
                </thead>
                <tbody id="ordersBody">
                    <tr><td colspan="7" style="text-align:center; padding: 40px; color: #1976d2;">⏳ Загрузка...</td></tr>
                </tbody>
            </table>
        </div>
    </div>
    
    <script>
        fetch('/api/orders')
            .then(response => response.json())
            .then(orders => {
                const tbody = document.getElementById('ordersBody');
                tbody.innerHTML = '';
                if(orders.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="7" style="text-align:center;">Заказов пока нет</td></tr>';
                    return;
                }
                orders.forEach(order => {
                    const row = tbody.insertRow();
                    const date = new Date(order.order_date).toLocaleDateString('ru-RU');
                    row.innerHTML = ` + "`" + `
                        <td>${order.id}</td>
                        <td>User ${order.user_id}</td>
                        <td>Product ${order.product_id}</td>
                        <td>${order.quantity}</td>
                        <td class="price">${order.total_price.toLocaleString()} ₽</td>
                        <td><span class="status ${order.status}">${order.status}</span></td>
                        <td>${date}</td>
                    ` + "`" + `;
                });
            })
            .catch(err => {
                document.getElementById('ordersBody').innerHTML = '<tr><td colspan="7" style="text-align:center;">Ошибка загрузки</td></tr>';
            });
    </script>
</body>
</html>`

	data := struct{ Username, Role string }{Username: session.Username, Role: session.Role}
	t, _ := template.New("orders").Parse(tmpl)
	t.Execute(w, data)
}

func (s *Server) getProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query("SELECT id, name, description, price, category, stock, COALESCE(image_url, ''), created_at FROM products")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Category, &p.Stock, &p.ImageURL, &p.CreatedAt)
		if err != nil {
			continue
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (s *Server) getUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query("SELECT id, username, email, COALESCE(full_name, ''), COALESCE(phone, ''), COALESCE(address, ''), COALESCE(role, 'user'), created_at FROM users")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.Phone, &u.Address, &u.Role, &u.CreatedAt)
		if err != nil {
			continue
		}
		users = append(users, u)
	}

	if users == nil {
		users = []User{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (s *Server) getOrders(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	
	var rows *sql.Rows
	var err error
	
	if session.Role == "admin" {
		rows, err = s.db.Query(`
			SELECT o.id, o.user_id, o.product_id, o.quantity, o.total_price, o.status, o.order_date, COALESCE(p.name, '') 
			FROM orders o 
			LEFT JOIN products p ON o.product_id = p.id 
			ORDER BY o.order_date DESC`)
	} else {
		rows, err = s.db.Query(`
			SELECT o.id, o.user_id, o.product_id, o.quantity, o.total_price, o.status, o.order_date, COALESCE(p.name, '') 
			FROM orders o 
			LEFT JOIN products p ON o.product_id = p.id 
			WHERE o.user_id = ? 
			ORDER BY o.order_date DESC`, session.UserID)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type OrderWithProduct struct {
		Order
		ProductName string `json:"product_name"`
	}

	var orders []OrderWithProduct
	for rows.Next() {
		var o OrderWithProduct
		err := rows.Scan(&o.ID, &o.UserID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.Status, &o.OrderDate, &o.ProductName)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}

	if orders == nil {
		orders = []OrderWithProduct{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	productID, _ := strconv.Atoi(r.FormValue("product_id"))
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))

	// Получаем цену товара
	var price float64
	err := s.db.QueryRow("SELECT price FROM products WHERE id = ?", productID).Scan(&price)
	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	totalPrice := price * float64(quantity)

	_, err = s.db.Exec("INSERT INTO orders (user_id, product_id, quantity, total_price) VALUES (?, ?, ?, ?)",
		userID, productID, quantity, totalPrice)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Order created successfully"))
}
