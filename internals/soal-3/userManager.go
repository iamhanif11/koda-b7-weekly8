package soal3

import (
	"errors"
	"fmt"
)

type User struct {
	ID   int
	Name string
}

type UserManager struct {
	Users map[int]*User
}

func (u *UserManager) AddUser(id int, name string) error {
	if _, exist := u.Users[id]; exist {
		return fmt.Errorf("Error user ID %d telah terdaftar", id)
	}

	u.Users[id] = &User{ID: id, Name: name}
	return nil
}

func (u *UserManager) GetUser(id int) (*User, error) {
	user, exist := u.Users[id]
	if !exist {
		return nil, errors.New("Error: User tidak ditemukan!")
	}
	return user, nil
}
