package main

import (
	"log"
	"net/http"

	"Primrose/handles"
	"Primrose/repo"
)

func main() {
	// подключаемся к базе
	r := repo.New()
	defer r.DB.Close()
	r.InitTables()

	// создаем обработчики и передаем им базу
	h := handles.New(r)

	// настраиваем маршруты (роутер)
	mux := http.NewServeMux()

	// маршрут для списка цветов
	mux.HandleFunc("/api/flowers", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListFlowers(w, r)
		case http.MethodPost:
			h.CreateFlower(w, r)
		default:
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	// маршрут для действий с конкретным цветком
	mux.HandleFunc("/api/flowers/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			h.DeleteFlower(w, r)
		} else {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	// запуск сервера
	log.Println("Сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
