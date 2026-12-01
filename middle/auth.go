package middle

import (
	"context"
	"net/http"
	"strings"

	"Primrose/domain"
	"Primrose/secret"
)

// middleware для проверки JWT-токена
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// заголовок Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Требуется токен", http.StatusUnauthorized)
			return
		}

		// ожидаем формат: Bearer <токен>
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Неверный формат токена", http.StatusUnauthorized)
			return
		}

		// проверяем токен
		userID, role, err := secret.ParseJWT(parts[1])
		if err != nil {
			http.Error(w, "Недействительный токен", http.StatusUnauthorized)
			return
		}

		// кладем данные пользователя в контекст запроса
		ctx := context.WithValue(r.Context(), "user_id", userID)
		ctx = context.WithValue(ctx, "role", role)

		// передаем управление дальше по цепочке.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// middleware, который пропускает только админов
func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// достаем роль из контекста
		role, ok := r.Context().Value("role").(domain.Role)
		if !ok || role != domain.RoleAdmin {
			http.Error(w, "Доступ запрещен (только для админа)", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
