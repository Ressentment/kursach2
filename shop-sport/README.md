# Интернет-магазин "Спортивный инвентарь"

Веб-приложение на Go для продажи спортивного инвентаря с базой данных SQLite.

## Возможности

- 🔐 Авторизация и регистрация пользователей
- 👥 Роли: пользователь и администратор
- 🛒 Корзина покупок
- 📦 Каталог товаров с поиском и фильтрацией
- 📋 История заказов
- ⚙️ Админ-панель для управления товарами
- 🎨 Современный адаптивный дизайн
- 🔔 Красивые уведомления

## Структура базы данных

### Таблица products (товары)
- id - уникальный идентификатор
- name - название товара
- description - описание
- price - цена
- category - категория
- stock - количество на складе
- created_at - дата создания

### Таблица users (пользователи)
- id - уникальный идентификатор
- username - имя пользователя
- email - электронная почта
- password - пароль (хешированный)
- full_name - полное имя
- phone - телефон
- address - адрес
- role - роль (user/admin)
- created_at - дата регистрации

### Таблица orders (заказы)
- id - уникальный идентификатор
- user_id - ID пользователя
- product_id - ID товара
- quantity - количество
- total_price - общая стоимость
- status - статус заказа (pending/completed)
- order_date - дата заказа

### Таблица cart (корзина)
- id - уникальный идентификатор
- user_id - ID пользователя
- product_id - ID товара
- quantity - количество
- added_at - дата добавления

## Запуск

1. Установите зависимости:
```bash
go mod tidy
```

2. Запустите приложение:
```bash
go run main.go database.go handlers.go models.go auth.go auth_handlers.go admin_api.go register.go cart_handlers.go order_details.go
```

3. Откройте браузер: http://localhost:8091

## Тестовые аккаунты

- **Администратор:** admin / admin123
- **Пользователь:** user / user123

## Страницы

- `/login` - вход в систему
- `/register` - регистрация
- `/` - главная страница с товарами
- `/products` - каталог товаров
- `/cart` - корзина
- `/orders` - мои заказы
- `/admin` - админ-панель (только для админов)
- `/users` - список пользователей (только для админов)

## API Endpoints

### Публичные
- POST /login - авторизация
- POST /register - регистрация
- GET /api/products - список товаров

### Для авторизованных
- GET /api/orders - список заказов
- GET /api/cart - содержимое корзины
- POST /api/cart/add - добавить в корзину
- POST /api/cart/update - обновить количество
- DELETE /api/cart/remove/{id} - удалить из корзины
- POST /api/cart/checkout - оформить заказ

### Для администраторов
- GET /api/users - список пользователей
- POST /api/admin/products - добавить товар
- PUT /api/admin/products/{id} - обновить товар
- DELETE /api/admin/products/{id} - удалить товар