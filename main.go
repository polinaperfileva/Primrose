package main

import (
	"log"
	"net/http"

	"Primrose/handles"
	"Primrose/middle"
	"Primrose/repo"
)

func main() {
	// подключение к базе
	r := repo.New()
	defer r.DB.Close()
	r.InitTables()

	// обработчики
	h := handles.New(r)

	// маршруты
	mux := http.NewServeMux()

	// регистрация и вход
	mux.HandleFunc("/api/register", h.Register)
	mux.HandleFunc("/api/login", h.Login)

	// список цветов
	mux.HandleFunc("/api/flowers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.ListFlowers(w, r)
		} else {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	// создание цветка (только админ)
	createFlowerHandler := http.HandlerFunc(h.CreateFlower)
	mux.Handle("/api/admin/flowers", middle.Auth(middle.AdminOnly(createFlowerHandler)))

	// удаление цветка (только админ)
	deleteFlowerHandler := http.HandlerFunc(h.DeleteFlower)
	mux.Handle("/api/admin/flowers/", middle.Auth(middle.AdminOnly(deleteFlowerHandler)))

	// запуск сервера
	log.Println("Сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
