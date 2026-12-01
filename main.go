package main

import (
	"log"
	"net/http"

	"Primrose/handles"
	"Primrose/middle"
	"Primrose/repo"
)

func main() {
	// подключаемся к базе
	r := repo.New()
	defer r.DB.Close()
	r.InitTables()

	// создаем обработчики
	h := handles.New(r)

	// настраиваем маршруты
	mux := http.NewServeMux()
	// статические файлы из папки static
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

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
	// оформление заказа
	createOrderHandler := http.HandlerFunc(h.CreateOrder)
	mux.Handle("/api/orders", middle.Auth(createOrderHandler))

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
