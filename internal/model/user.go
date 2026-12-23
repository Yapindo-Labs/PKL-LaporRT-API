package model

type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	HouseNumber  string `json:"house_number"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type RegisterRequest struct {
	Name        string `json:"name"`
	HouseNumber string `json:"house_number"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}