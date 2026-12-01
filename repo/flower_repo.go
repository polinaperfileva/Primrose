package repo

import (
	"Primrose/domain"
	"database/sql"
)

// добавляет новый цветок в бд
func (r *Repo) CreateFlower(f *domain.Flower) (int, error) {
	var id int
	query := `INSERT INTO flowers (name, price, stock, description) 
			  VALUES ($1, $2, $3, $4) RETURNING id`

	err := r.DB.QueryRow(query, f.Name, f.Price, f.Stock, f.Description).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// получает список всех цветов
func (r *Repo) ListFlowers() ([]domain.Flower, error) {
	rows, err := r.DB.Query("SELECT id, name, price, stock, description FROM flowers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flowers := []domain.Flower{}
	for rows.Next() {
		var f domain.Flower
		err := rows.Scan(&f.ID, &f.Name, &f.Price, &f.Stock, &f.Description)
		if err != nil {
			return nil, err
		}
		flowers = append(flowers, f)
	}
	return flowers, nil
}

// получает один цветок по его ID
func (r *Repo) GetFlowerByID(id int) (*domain.Flower, error) {
	var f domain.Flower
	query := `SELECT id, name, price, stock, description FROM flowers WHERE id = $1`

	err := r.DB.QueryRow(query, id).Scan(&f.ID, &f.Name, &f.Price, &f.Stock, &f.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Цветок не найден
		}
		return nil, err
	}
	return &f, nil
}

// обновляет данные цветка
func (r *Repo) UpdateFlower(f *domain.Flower) error {
	query := `UPDATE flowers SET name = $1, price = $2, stock = $3, description = $4 WHERE id = $5`
	_, err := r.DB.Exec(query, f.Name, f.Price, f.Stock, f.Description, f.ID)
	return err
}

// удаляет цветок из базы
func (r *Repo) DeleteFlower(id int) error {
	query := `DELETE FROM flowers WHERE id = $1`
	_, err := r.DB.Exec(query, id)
	return err
}
