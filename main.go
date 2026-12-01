package main

import (
	"log"
	"net/http"

	"Primrose/handles"
	"Primrose/middle"
	"Primrose/repo"
)

func main() {
	// 1. Подключаемся к базе.
	r := repo.New()
	defer r.DB.Close()
	r.InitTables()

	// 2. Создаем обработчики.
	h := handles.New(r)

	// 3. Настраиваем маршруты.
	mux := http.NewServeMux()

	// Регистрация и вход
	mux.HandleFunc("/api/register", h.Register)
	mux.HandleFunc("/api/login", h.Login)

	// Список цветов
	mux.HandleFunc("/api/flowers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.ListFlowers(w, r)
		} else {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	// Создание цветка (только админ)
	createFlowerHandler := http.HandlerFunc(h.CreateFlower)
	mux.Handle("/api/admin/flowers", middle.Auth(middle.AdminOnly(createFlowerHandler)))

	// Удаление цветка (только админ)
	deleteFlowerHandler := http.HandlerFunc(h.DeleteFlower)
	mux.Handle("/api/admin/flowers/", middle.Auth(middle.AdminOnly(deleteFlowerHandler)))

	// 4. Запускаем сервер.
	log.Println("Сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
