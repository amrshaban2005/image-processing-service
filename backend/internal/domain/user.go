package domain

import (
	"errors"
	"time"
)

var ErrUsernameExists = errors.New("username already exists")
var ErrInvalidInput = errors.New("invalid input")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidToken = errors.New("invalid token")

type User struct {
	ID           string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}
