package main

import (
	"html/template"
	"net/http"
)

func (s *Server) registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		http.ServeFile(w, r, "register.html")
		return
	}

	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("password_confirm")
	fullName := r.FormValue("full_name")
	phone := r.FormValue("phone")
	address := r.FormValue("address")

	if username == "" || password == "" || email == "" {
		http.Redirect(w, r, "/register?error=Заполните обязательные поля", http.StatusSeeOther)
		return
	}
	
	if password != confirmPassword {
		http.Redirect(w, r, "/register?error=Пароли не совпадают", http.StatusSeeOther)
		return
	}

	_, err := s.db.Exec("INSERT INTO users (username, email, password, full_name, phone, address) VALUES (?, ?, ?, ?, ?, ?)",
		username, email, password, fullName, phone, address)
	
	if err != nil {
		http.Redirect(w, r, "/register?error=Ошибка: "+err.Error(), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/login?success=Регистрация успешна!", http.StatusSeeOther)
}

func (s *Server) registerHandlerOld(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Регистрация - Спортивный инвентарь</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 50%, #90caf9 100%); min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 20px; }
        .register-form { background: white; padding: 40px; border-radius: 20px; box-shadow: 0 10px 40px rgba(33,150,243,0.15); width: 500px; border: 1px solid rgba(33,150,243,0.1); }
        .logo { text-align: center; margin-bottom: 25px; }
        .logo-icon { font-size: 50px; margin-bottom: 5px; }
        .register-form h1 { text-align: center; color: #1976d2; margin-bottom: 8px; font-size: 26px; }
        .subtitle { text-align: center; color: #64b5f6; margin-bottom: 25px; font-size: 13px; }
        .form-group { margin-bottom: 18px; }
        .form-group label { display: block; margin-bottom: 8px; color: #1976d2; font-weight: 600; font-size: 13px; }
        .form-group input { width: 100%; padding: 12px 16px; border: 2px solid #e3f2fd; border-radius: 10px; font-size: 14px; transition: all 0.3s; background: #f8fbff; }
        .form-group input:focus { outline: none; border-color: #42a5f5; background: white; box-shadow: 0 0 0 3px rgba(33,150,243,0.1); }
        .form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 15px; }
        .btn { width: 100%; padding: 14px; background: linear-gradient(135deg, #42a5f5 0%, #1976d2 100%); color: white; border: none; border-radius: 12px; font-size: 16px; font-weight: 600; cursor: pointer; transition: all 0.3s; margin-top: 10px; }
        .btn:hover { transform: translateY(-2px); box-shadow: 0 8px 20px rgba(33,150,243,0.3); }
        .error { color: #f44336; text-align: center; margin-bottom: 20px; background: #ffebee; padding: 12px; border-radius: 8px; font-size: 13px; }
        .success { color: #4caf50; text-align: center; margin-bottom: 20px; background: #e8f5e9; padding: 12px; border-radius: 8px; font-size: 13px; }
        .login-link { text-align: center; margin-top: 20px; padding-top: 20px; border-top: 1px solid #e3f2fd; color: #424242; font-size: 14px; }
        .login-link a { color: #42a5f5; text-decoration: none; font-weight: 600; transition: all 0.3s; }
        .login-link a:hover { color: #1976d2; }
    </style>
</head>
<body>
    <div class="register-form">
        <div class="logo">
            <div class="logo-icon">✨</div>
        </div>
        <h1>Создать аккаунт</h1>
        <div class="subtitle">Заполните форму для регистрации</div>
        {{if .Error}}<div class="error">❌ {{.Error}}</div>{{end}}
        {{if .Success}}<div class="success">✅ {{.Success}}</div>{{end}}
        <form method="POST">
            <div class="form-group">
                <label>👤 Логин</label>
                <input type="text" name="username" placeholder="Выберите логин" required minlength="3">
            </div>
            <div class="form-group">
                <label>✉️ Email</label>
                <input type="email" name="email" placeholder="Ваш email" required>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label>🔒 Пароль</label>
                    <input type="password" name="password" placeholder="Мин. 6 символов" required minlength="6">
                </div>
                <div class="form-group">
                    <label>🔐 Повторите</label>
                    <input type="password" name="confirm_password" placeholder="Повторите пароль" required minlength="6">
                </div>
            </div>
            <div class="form-group">
                <label>📛 Полное имя</label>
                <input type="text" name="full_name" placeholder="Ваше имя (необязательно)">
            </div>
            <div class="form-group">
                <label>📞 Телефон</label>
                <input type="tel" name="phone" placeholder="+7 (___) ___-__-__ (необязательно)">
            </div>
            <div class="form-group">
                <label>📍 Адрес</label>
                <input type="text" name="address" placeholder="Адрес доставки (необязательно)">
            </div>
            <button type="submit" class="btn">🚀 Зарегистрироваться</button>
        </form>
        
        <div class="login-link">
            Уже есть аккаунт? <a href="/login">Войти →</a>
        </div>
    </div>
</body>
</html>`
		
		data := struct{ Error, Success string }{
			Error: r.URL.Query().Get("error"),
			Success: r.URL.Query().Get("success"),
		}
		t, _ := template.New("register").Parse(tmpl)
		t.Execute(w, data)
		return
	}

	// POST запрос - обработка регистрации
	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	fullName := r.FormValue("full_name")
	phone := r.FormValue("phone")
	address := r.FormValue("address")

	// Минимальная валидация
	if username == "" || password == "" || email == "" {
		http.Redirect(w, r, "/register?error=Заполните обязательные поля", http.StatusSeeOther)
		return
	}
	
	if password != confirmPassword {
		http.Redirect(w, r, "/register?error=Пароли не совпадают", http.StatusSeeOther)
		return
	}

	// Создание пользователя без поля role (оно будет по умолчанию 'user')
	_, err := s.db.Exec("INSERT INTO users (username, email, password, full_name, phone, address) VALUES (?, ?, ?, ?, ?, ?)",
		username, email, password, fullName, phone, address)
	
	if err != nil {
		// Если ошибка уникальности
		if err.Error() == "UNIQUE constraint failed: users.username" || err.Error() == "UNIQUE constraint failed: users.email" {
			http.Redirect(w, r, "/register?error=Пользователь с таким логином или email уже существует", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/register?error=Ошибка создания аккаунта: "+err.Error(), http.StatusSeeOther)
		}
		return
	}

	http.Redirect(w, r, "/login?success=Регистрация успешна! Теперь можете войти", http.StatusSeeOther)
}