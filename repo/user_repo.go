package repo

import (
	"Primrose/domain"
)

// добавляет нового пользователя в бд
func (r *Repo) CreateUser(u *domain.User) (domain.UserID, error) {
	var id int
	query := `INSERT INTO users (login, password_hash, role) 
			  VALUES ($1, $2, $3) RETURNING id`

	err := r.DB.QueryRow(query, u.Login, u.PasswordHash, u.Role).Scan(&id)
	if err != nil {
		return 0, err
	}
	return domain.UserID(id), nil
}

// находит пользователя по логину
func (r *Repo) GetUserByLogin(login string) (*domain.User, error) {
	var u domain.User
	query := `SELECT id, login, password_hash, role FROM users WHERE login = $1`

	err := r.DB.QueryRow(query, login).Scan(&u.ID, &u.Login, &u.PasswordHash, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
