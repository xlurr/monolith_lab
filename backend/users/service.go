package users

import "errors"

var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@mail.com"},
	{ID: 2, Name: "Bob", Email: "bob@mail.com"},
}
var lastID = 2

func GetAll() []User { return users }

func GetByID(id int) (*User, error) {
	for _, u := range users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, errors.New("user not found")
}

func Create(u User) (*User, error) {
	lastID++
	u.ID = lastID
	users = append(users, u)
	return &u, nil
}
