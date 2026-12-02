package repo

import (
	"database/sql"
	"log"

	"Primrose/secret"

	_ "github.com/lib/pq"
)

type Repo struct {
	DB *sql.DB
}

func New() *Repo {
	connStr := "user=postgres password=fireofyourSoulMisha dbname=postgres sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("База данных не отвечает:", err)
	}

	log.Println("Успешно подключились к PostgreSQL!")
	return &Repo{DB: db}
}

func (r *Repo) InitTables() {
	queries := []string{
		// таблица пользователей (клиенты и админы)
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			login VARCHAR(50) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(20) NOT NULL DEFAULT 'client'
		);`,
		// таблица цветов
		`CREATE TABLE IF NOT EXISTS flowers (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			price DECIMAL(10,2) NOT NULL,
			stock INT NOT NULL DEFAULT 0,
			description TEXT,
			image_url TEXT
		);`,
		// таблица заказов
		`CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INT REFERENCES users(id),
			total_price DECIMAL(10,2) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
		// таблица состава заказа
		`CREATE TABLE IF NOT EXISTS order_items (
			id SERIAL PRIMARY KEY,
			order_id INT REFERENCES orders(id) ON DELETE CASCADE,
			flower_id INT REFERENCES flowers(id),
			quantity INT NOT NULL
		);`,
	}

	for _, q := range queries {
		if _, err := r.DB.Exec(q); err != nil {
			log.Fatal("Ошибка создания таблицы:", err)
		}
	}
	log.Println("Все таблицы успешно проверены/созданы!")

	// Создаем админа, если его нет
	var count int
	r.DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if count == 0 {
		hash, _ := secret.HashPassword("admin123") // Используем функцию из secret
		r.DB.Exec("INSERT INTO users (login, password_hash, role) VALUES ('admin', $1, 'admin')", hash)
		log.Println("Создан администратор: логин 'admin', пароль 'admin123'")
	}
}
