package handles

import (
	"encoding/json"
	"net/http"

	"Primrose/domain"
	"Primrose/secret"
)

// структура для запроса на регистрацию
type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// обработчик регистрации
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверные данные", http.StatusBadRequest)
		return
	}

	// хэшируем пароль
	hash, err := secret.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Ошибка хэширования пароля", http.StatusInternalServerError)
		return
	}

	// создаем пользователя (по умолчанию — клиент)
	user := &domain.User{
		Login:        req.Login,
		PasswordHash: hash,
		Role:         domain.RoleClient,
	}

	id, err := h.Repo.CreateUser(user)
	if err != nil {
		http.Error(w, "Ошибка регистрации (возможно, логин занят)", http.StatusConflict)
		return
	}

	user.ID = id
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Пользователь создан"})
}

// обработчик входа
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверные данные", http.StatusBadRequest)
		return
	}

	// ищем пользователя
	user, err := h.Repo.GetUserByLogin(req.Login)
	if err != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	// проверяем пароль
	if !secret.CheckPasswordHash(req.Password, user.PasswordHash) {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	// генерируем токен
	token, err := secret.GenerateJWT(user)
	if err != nil {
		http.Error(w, "Ошибка создания токена", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
