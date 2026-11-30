package handles

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"Primrose/domain"
	"Primrose/repo"
)

// структура, которая хранит подключение к репозиторию
type Handler struct {
	Repo *repo.Repo
}

// создает новый обработчик
func New(r *repo.Repo) *Handler {
	return &Handler{Repo: r}
}

// возвращает список всех цветов
func (h *Handler) ListFlowers(w http.ResponseWriter, r *http.Request) {
	flowers, err := h.Repo.ListFlowers()
	if err != nil {
		http.Error(w, "Ошибка получения списка цветов", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(flowers)
}

// добавляет новый цветок
func (h *Handler) CreateFlower(w http.ResponseWriter, r *http.Request) {
	var f domain.Flower
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	id, err := h.Repo.CreateFlower(&f)
	if err != nil {
		http.Error(w, "Ошибка сохранения в БД", http.StatusInternalServerError)
		return
	}

	f.ID = id
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(f)
}

// удаляет цветок по ID
func (h *Handler) DeleteFlower(w http.ResponseWriter, r *http.Request) {
	// получаем ID из пути
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Не указан ID цветка", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(pathParts[3])
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if err := h.Repo.DeleteFlower(id); err != nil {
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 — успешно удалено
}
