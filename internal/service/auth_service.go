package service

import (
	"errors"
	"strings"
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AppError struct {
	Status  int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	return e.Message
}

type JWTClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *AuthService) Register(req model.RegisterRequest) (*model.User, error) {
	name := strings.TrimSpace(req.Name)
	houseNumber := strings.TrimSpace(req.HouseNumber)
	username := strings.TrimSpace(req.Username)
	password := req.Password

	if name == "" || houseNumber == "" || username == "" || strings.TrimSpace(password) == "" {
		return nil, &AppError{Status: 400, Message: "Nama, nomor rumah, username, dan password wajib diisi"}
	}
	if strings.ContainsAny(username, " \t\n\r") {
		return nil, &AppError{Status: 400, Message: "Username tidak boleh mengandung spasi"}
	}
	if len([]rune(username)) < 3 {
		return nil, &AppError{Status: 400, Message: "Username minimal 3 karakter"}
	}
	if len([]rune(password)) < 6 {
		return nil, &AppError{Status: 400, Message: "Password minimal 6 karakter"}
	}
	if len(password) > 72 {
		return nil, &AppError{Status: 400, Message: "Password maksimal 72 byte"}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.CreateResident(name, houseNumber, username, string(hashed))
	if err != nil {
		if errors.Is(err, repository.ErrUsernameExists) {
			return nil, &AppError{Status: 409, Message: "Username sudah digunakan"}
		}
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(req model.LoginRequest) (*model.LoginResponse, error) {
	username := strings.TrimSpace(req.Username)
	password := req.Password

	if username == "" || strings.TrimSpace(password) == "" {
		return nil, &AppError{Status: 400, Message: "Username dan password wajib diisi"}
	}

	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, &AppError{Status: 401, Message: "Username atau password salah"}
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, &AppError{Status: 401, Message: "Username atau password salah"}
	}

	now := time.Now().UTC()
	claims := JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := tokenObj.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token: tokenStr,
		User:  *user,
	}, nil
}

func (s *AuthService) GetProfile(userID int64) (*model.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengguna tidak ditemukan"}
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) UpdatePassword(userID int64, req model.UpdatePasswordRequest) error {
	if strings.TrimSpace(req.OldPassword) == "" || strings.TrimSpace(req.NewPassword) == "" {
		return &AppError{Status: 400, Message: "Password lama dan password baru wajib diisi"}
	}
	if len([]rune(req.NewPassword)) < 6 {
		return &AppError{Status: 400, Message: "Password baru minimal 6 karakter"}
	}
	if len(req.NewPassword) > 72 {
		return &AppError{Status: 400, Message: "Password baru maksimal 72 byte"}
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return &AppError{Status: 404, Message: "Pengguna tidak ditemukan"}
		}
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return &AppError{Status: 400, Message: "Password lama salah"}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(userID, string(hashed))
}