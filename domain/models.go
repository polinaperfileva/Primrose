package domain

import (
	"fmt"
	"time"
)

// алиас для ID пользователя
type UserID = int

// тип для роли (админ или клиент)
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleClient Role = "client"
)

// структура пользователя
type User struct {
	ID           UserID    `json:"id"`
	Login        string    `json:"login"`
	PasswordHash string    `json:"-"` // Пароль не будет отдаваться в JSON
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// метод структуры (проверяет, админ ли это)
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// структура цветка
type Flower struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
}

// метод структуры Flower (красиво выводит цену)
func (f *Flower) GetFormattedPrice() string {
	return fmt.Sprintf("%s — %.2f руб.", f.Name, f.Price)
}
