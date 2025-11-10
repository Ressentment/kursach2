package main

import (
	"html/template"
	"net/http"
	"time"
)

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		http.ServeFile(w, r, "login.html")
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	
	var userID int
	var role, dbPassword string
	err := s.db.QueryRow("SELECT id, COALESCE(role, 'user'), password FROM users WHERE username = ?", 
		username).Scan(&userID, &role, &dbPassword)
	
	if err != nil {
		http.Redirect(w, r, "/login?error=Пользователь не найден", http.StatusSeeOther)
		return
	}
	
	if dbPassword != password {
		http.Redirect(w, r, "/login?error=Неверный пароль", http.StatusSeeOther)
		return
	}

	sessionID := createSession(userID, username, role)
	
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	}
	http.SetCookie(w, cookie)

	if role == "admin" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (s *Server) loginHandlerOld(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Вход - Спортивный инвентарь</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: linear-gradient(135deg, #e3f2fd 0%, #bbdefb 50%, #90caf9 100%); min-height: 100vh; display: flex; align-items: center; justify-content: center; }
        .login-form { background: white; padding: 50px 40px; border-radius: 20px; box-shadow: 0 10px 40px rgba(33,150,243,0.15); width: 420px; border: 1px solid rgba(33,150,243,0.1); }
        .logo { text-align: center; margin-bottom: 30px; }
        .logo-icon { font-size: 60px; margin-bottom: 10px; }
        .login-form h1 { text-align: center; color: #1976d2; margin-bottom: 10px; font-size: 28px; }
        .subtitle { text-align: center; color: #64b5f6; margin-bottom: 30px; font-size: 14px; }
        .form-group { margin-bottom: 20px; }
        .form-group label { display: block; margin-bottom: 8px; color: #1976d2; font-weight: 600; font-size: 14px; }
        .form-group input { width: 100%; padding: 14px 18px; border: 2px solid #e3f2fd; border-radius: 12px; font-size: 15px; transition: all 0.3s; background: #f8fbff; }
        .form-group input:focus { outline: none; border-color: #42a5f5; background: white; box-shadow: 0 0 0 3px rgba(33,150,243,0.1); }
        .btn { width: 100%; padding: 14px; background: linear-gradient(135deg, #42a5f5 0%, #1976d2 100%); color: white; border: none; border-radius: 12px; font-size: 16px; font-weight: 600; cursor: pointer; transition: all 0.3s; margin-top: 10px; }
        .btn:hover { transform: translateY(-2px); box-shadow: 0 8px 20px rgba(33,150,243,0.3); }
        .test-accounts { margin-top: 25px; padding: 20px; background: linear-gradient(135deg, #e3f2fd 0%, #f8fbff 100%); border-radius: 12px; font-size: 13px; border: 1px solid #bbdefb; }
        .test-accounts h3 { color: #1976d2; margin-bottom: 12px; font-size: 14px; }
        .account { margin-bottom: 8px; color: #424242; padding: 6px 0; }
        .account strong { color: #1976d2; }
        .register-link { text-align: center; margin-top: 15px; padding-top: 15px; border-top: 1px solid #e3f2fd; }
        .register-link a { color: #42a5f5; text-decoration: none; font-weight: 600; transition: all 0.3s; }
        .register-link a:hover { color: #1976d2; }
        .error { color: #f44336; text-align: center; margin-bottom: 20px; background: #ffebee; padding: 12px; border-radius: 8px; font-size: 14px; }
        .success { color: #4caf50; text-align: center; margin-bottom: 20px; background: #e8f5e9; padding: 12px; border-radius: 8px; font-size: 14px; }
    </style>
</head>
<body>
    <div class="login-form">
        <div class="logo">
            <div class="logo-icon">🏆</div>
        </div>
        <h1>Добро пожаловать!</h1>
        <div class="subtitle">Войдите в свой аккаунт</div>
        {{if .Error}}<div class="error">❌ {{.Error}}</div>{{end}}
        {{if .Success}}<div class="success">✅ {{.Success}}</div>{{end}}
        <form method="POST">
            <div class="form-group">
                <label>👤 Логин</label>
                <input type="text" name="username" placeholder="Введите логин" required>
            </div>
            <div class="form-group">
                <label>🔒 Пароль</label>
                <input type="password" name="password" placeholder="Введите пароль" required>
            </div>
            <button type="submit" class="btn">🚀 Войти</button>
        </form>
        
        <div class="test-accounts">
            <h3>💡 Тестовые аккаунты</h3>
            <div class="account"><strong>Администратор:</strong> admin / admin123</div>
            <div class="account"><strong>Пользователь:</strong> user / user123</div>
            <div class="register-link">
                <a href="/register">✨ Создать новый аккаунт</a>
            </div>
        </div>
    </div>
</body>
</html>`
		
		data := struct{ Error, Success string }{
			Error: r.URL.Query().Get("error"),
			Success: r.URL.Query().Get("success"),
		}
		t, _ := template.New("login").Parse(tmpl)
		t.Execute(w, data)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	
	// Простая проверка без хеширования для отладки
	var userID int
	var role, fullName, dbPassword string
	err := s.db.QueryRow("SELECT id, role, full_name, password FROM users WHERE username = ?", 
		username).Scan(&userID, &role, &fullName, &dbPassword)
	
	if err != nil {
		http.Redirect(w, r, "/login?error=Пользователь не найден", http.StatusSeeOther)
		return
	}
	
	// Проверяем пароль (сначала простой текст, потом хеш)
	hashedPassword := hashPassword(password)
	if dbPassword != password && dbPassword != hashedPassword {
		http.Redirect(w, r, "/login?error=Неверный пароль", http.StatusSeeOther)
		return
	}

	sessionID := createSession(userID, username, role)
	
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	}
	http.SetCookie(w, cookie)

	if role == "admin" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (s *Server) logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		delete(sessions, cookie.Value)
	}
	
	cookie = &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(-1 * time.Hour),
	}
	http.SetCookie(w, cookie)
	
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}