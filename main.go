package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Primrose/handles"
	"Primrose/middle"
	"Primrose/repo"
)

func main() {
	// подключаемся к базе
	r := repo.New()
	defer r.DB.Close()
	r.DB.Exec("DROP TABLE IF EXISTS order_items, orders, flowers")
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

	// просмотр заказов (только админ)
	listOrdersHandler := http.HandlerFunc(h.ListOrders)
	mux.Handle("/api/admin/orders", middle.Auth(middle.AdminOnly(listOrdersHandler)))

	// запуск сервера
	// настраиваем сервер с таймаутами
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// запускаем сервер в отдельной горутине
	go func() {
		log.Println("Сервер запущен на http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	// ждем сигнал от ОС
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Получен сигнал завершения. Начинаем Graceful Shutdown...")

	// 5 секунд на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка принудительного завершения: %v", err)
	}

	log.Println("Сервер успешно остановлен.")
}
