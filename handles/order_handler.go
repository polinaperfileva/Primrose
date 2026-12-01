package handles

import (
	"encoding/json"
	"net/http"

	"Primrose/domain"
)

// структура для одного цветка в заказе
type OrderItemRequest struct {
	FlowerID int `json:"flower_id"`
	Quantity int `json:"quantity"`
}

// обработчик оформления заказа
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// 1. Достаем ID пользователя из контекста (его туда положил Auth middleware).
	userID, ok := r.Context().Value("user_id").(domain.UserID)
	if !ok {
		http.Error(w, "Пользователь не авторизован", http.StatusUnauthorized)
		return
	}

	// чтение списка цветов из запроса
	var items []OrderItemRequest
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	if len(items) == 0 {
		http.Error(w, "Корзина пуста", http.StatusBadRequest)
		return
	}

	var totalPrice float64

	// проверяем каждый цветок и считаем сумму
	for _, item := range items {
		price, stock, err := h.Repo.GetFlowerPriceAndStock(item.FlowerID)
		if err != nil {
			http.Error(w, "Цветок не найден", http.StatusNotFound)
			return
		}

		if stock < item.Quantity {
			http.Error(w, "Недостаточно цветов на складе", http.StatusConflict)
			return
		}

		totalPrice += price * float64(item.Quantity)
	}

	// создание заказа
	orderID, err := h.Repo.CreateOrder(userID, totalPrice)
	if err != nil {
		http.Error(w, "Ошибка создания заказа", http.StatusInternalServerError)
		return
	}

	// добавляем цветы в заказ и списываем со склада
	for _, item := range items {
		h.Repo.AddOrderItem(orderID, item.FlowerID, item.Quantity)

		_, stock, _ := h.Repo.GetFlowerPriceAndStock(item.FlowerID)
		h.Repo.UpdateFlowerStock(item.FlowerID, stock-item.Quantity)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Заказ успешно оформлен",
		"order_id": orderID,
		"total":    totalPrice,
	})
}
