package user

import "time"

type User struct {
	ID        int64      `db:"id"`
	UUID      string     `db:"uuid"`
	Username  string     `db:"username"`
	Email     string     `db:"email"`
	Password  string     `db:"password" json:"-"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

type NewUserParam struct {
	UUID      string
	Username  string
	Email     string
	Password  string
	CreatedAt time.Time
}

type RegisterUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginUserResponse struct {
	Username     string `json:"username"`
	Email        string `json:"email"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
