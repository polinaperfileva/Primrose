package repo

import (
	"Primrose/domain"
)

// структура для вывода заказа
type OrderInfo struct {
	ID         int     `json:"id"`
	UserLogin  string  `json:"user_login"`
	TotalPrice float64 `json:"total_price"`
	CreatedAt  string  `json:"created_at"`
}

// создает новый заказ для пользователя
func (r *Repo) CreateOrder(userID domain.UserID, totalPrice float64) (int, error) {
	var orderID int
	query := `INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id`
	err := r.DB.QueryRow(query, userID, totalPrice).Scan(&orderID)
	return orderID, err
}

// добавляет цветок в заказ
func (r *Repo) AddOrderItem(orderID, flowerID, quantity int) error {
	query := `INSERT INTO order_items (order_id, flower_id, quantity) VALUES ($1, $2, $3)`
	_, err := r.DB.Exec(query, orderID, flowerID, quantity)
	return err
}

// получает цену и остаток цветка
func (r *Repo) GetFlowerPriceAndStock(id int) (float64, int, error) {
	var price float64
	var stock int
	query := `SELECT price, stock FROM flowers WHERE id = $1`
	err := r.DB.QueryRow(query, id).Scan(&price, &stock)
	return price, stock, err
}

// уменьшает остаток цветка после покупки
func (r *Repo) UpdateFlowerStock(id int, newStock int) error {
	query := `UPDATE flowers SET stock = $1 WHERE id = $2`
	_, err := r.DB.Exec(query, newStock, id)
	return err
}

// получает список всех заказов
func (r *Repo) ListOrders() ([]OrderInfo, error) {
	query := `SELECT o.id, u.login, o.total_price, o.created_at 
			  FROM orders o 
			  JOIN users u ON o.user_id = u.id 
			  ORDER BY o.created_at DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []OrderInfo
	for rows.Next() {
		var o OrderInfo
		err := rows.Scan(&o.ID, &o.UserLogin, &o.TotalPrice, &o.CreatedAt)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}
