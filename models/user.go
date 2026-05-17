package models

type User struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"` // don't show password on response
}

// In Memory storage (change to DB later)
var Users = []User{}
var NextID uint = 1
