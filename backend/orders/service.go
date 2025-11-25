package orders

import "errors"

var orders []Order
var lastID = 0

func GetAll() []Order { return orders }

func GetByID(id int) (*Order, error) {
	for _, order := range orders {
		if order.ID == id {
			return &order, nil
		}
	}
	return nil, errors.New("order not found")
}

func Create(o Order) (*Order, error) {
	// Бизнес-логика: проверка лимита заказа
	// В реальном приложении здесь была бы проверка существования пользователя и товара
	total := o.Quantity * 100 // упрощенный расчет

	if total > 10000 {
		return nil, errors.New("order total exceeds 10,000 limit")
	}

	lastID++
	o.ID = lastID
	orders = append(orders, o)
	return &o, nil
}
