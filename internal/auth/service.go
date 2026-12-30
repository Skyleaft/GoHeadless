package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"GoHeadless/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// Claims represents the JWT payload
type Claims struct {
	UserID      string   `json:"user_id"`
	RoleID      string   `json:"role_id"`
	RoleIDs     []string `json:"role_ids,omitempty"`
	IsSuperuser bool     `json:"is_superuser"`
	jwt.RegisteredClaims
}

// LoginRequest is the payload for a login action
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse is what is returned after a successful login
type LoginResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

// RegisterRequest is the payload for creating a new user
type RegisterRequest struct {
	Username  string   `json:"username" validate:"required"`
	Email     string   `json:"email,omitempty"`
	AvatarURL string   `json:"avatar_url,omitempty"`
	Password  string   `json:"password" validate:"required"`
	RoleID    string   `json:"role_id,omitempty"`
	RoleIDs   []string `json:"role_ids,omitempty"`
}

// UpdateUserRequest is the payload for editing an existing user
type UpdateUserRequest struct {
	Username     *string  `json:"username,omitempty"`
	Email        *string  `json:"email,omitempty"`
	AvatarURL    *string  `json:"avatar_url,omitempty"`
	Password     *string  `json:"password,omitempty"`
	RoleID       *string  `json:"role_id,omitempty"`
	RoleIDs      []string `json:"role_ids,omitempty"`
	ActiveStatus *bool    `json:"active_status,omitempty"`
}

// ResetLinkResponse returns a one-time password reset token and path.
type ResetLinkResponse struct {
	Token     string    `json:"token"`
	ResetPath string    `json:"reset_path"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Service is the interface for the auth service
type Service interface {
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	Register(ctx context.Context, req RegisterRequest) (*domain.User, error)
	ValidateToken(tokenStr string) (*Claims, error)
	ForgotPassword(ctx context.Context, identifier string) error
	ResetPassword(ctx context.Context, token string, newPassword string) error

	// Admin Operations
	GetAllRoles(ctx context.Context) ([]domain.Role, error)
	CreateRole(ctx context.Context, role *domain.Role) error
	UpdateRole(ctx context.Context, role *domain.Role) error
	DeleteRole(ctx context.Context, id string) error

	GetAllUsers(ctx context.Context) ([]domain.User, error)
	UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*domain.User, error)
	DeleteUser(ctx context.Context, id string) error
	CreateResetLink(ctx context.Context, id string) (*ResetLinkResponse, error)

	GetStats(ctx context.Context) (map[string]int64, error)
}

type service struct {
	repo        Repository
	collRepo    domain.CollectionRepository
	recordRepo  domain.RecordRepository
	secret      string
}

func NewService(repo Repository, collRepo domain.CollectionRepository, recordRepo domain.RecordRepository) Service {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "changeme-set-jwt-secret-in-env"
	}
	return &service{
		repo:       repo,
		collRepo:   collRepo,
		recordRepo: recordRepo,
		secret:     secret,
	}
}

func (s *service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}
	if !user.ActiveStatus {
		return nil, errors.New("account is disabled")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{Token: token, User: *user}, nil
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (*domain.User, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, errors.New("username is required")
	}
	if req.Password == "" {
		return nil, errors.New("password is required")
	}
	if existing, _ := s.repo.GetUserByUsername(ctx, username); existing != nil {
		return nil, errors.New("username already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	roleIDs, err := normalizeRoleIDs(req.RoleID, req.RoleIDs)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return nil, errors.New("at least one role is required")
	}

	user := &domain.User{
		Username:     username,
		Email:        strings.TrimSpace(req.Email),
		AvatarURL:    strings.TrimSpace(req.AvatarURL),
		PasswordHash: string(hash),
		RoleID:       roleIDs[0],
		RoleIDs:      roleIDs,
		ActiveStatus: true,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *service) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}
	user, err := s.repo.GetUserByID(ctx, oid)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if req.Username != nil {
		u := strings.TrimSpace(*req.Username)
		if u == "" {
			return nil, errors.New("username cannot be empty")
		}
		if u != user.Username {
			if existing, _ := s.repo.GetUserByUsername(ctx, u); existing != nil && existing.ID != user.ID {
				return nil, errors.New("username already exists")
			}
			user.Username = u
		}
	}

	if req.Email != nil {
		user.Email = strings.TrimSpace(*req.Email)
	}
	if req.AvatarURL != nil {
		user.AvatarURL = strings.TrimSpace(*req.AvatarURL)
	}
	if req.ActiveStatus != nil {
		if user.IsInitialAdmin && !*req.ActiveStatus {
			return nil, errors.New("cannot disable the initial superadmin account")
		}
		user.ActiveStatus = *req.ActiveStatus
	}

	if req.RoleIDs != nil || req.RoleID != nil {
		single := ""
		if req.RoleID != nil {
			single = *req.RoleID
		}
		roleIDs, err := normalizeRoleIDs(single, req.RoleIDs)
		if err != nil {
			return nil, err
		}
		if len(roleIDs) == 0 && !user.IsInitialAdmin {
			return nil, errors.New("at least one role is required")
		}
		user.RoleIDs = roleIDs
		if len(roleIDs) > 0 {
			user.RoleID = roleIDs[0]
		}
	}

	if req.Password != nil && *req.Password != "" {
		if len(*req.Password) < 6 {
			return nil, errors.New("password must be at least 6 characters")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
		user.ResetTokenHash = ""
		user.ResetTokenExpires = nil
	}

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *service) CreateResetLink(ctx context.Context, id string) (*ResetLinkResponse, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}
	user, err := s.repo.GetUserByID(ctx, oid)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return s.issueResetToken(ctx, user)
}

func (s *service) ForgotPassword(ctx context.Context, identifier string) error {
	id := strings.TrimSpace(identifier)
	if id == "" {
		return errors.New("username or email is required")
	}
	user, err := s.repo.GetUserByUsername(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		user, err = s.repo.GetUserByEmail(ctx, id)
		if err != nil {
			return err
		}
	}
	// Do not leak whether the account exists
	if user == nil {
		return nil
	}
	resp, err := s.issueResetToken(ctx, user)
	if err != nil {
		return err
	}
	log.Printf("[AUTH] Password reset link for %s: %s (expires %s)", user.Username, resp.ResetPath, resp.ExpiresAt.Format(time.RFC3339))
	return nil
}

func (s *service) ResetPassword(ctx context.Context, token string, newPassword string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return errors.New("reset token is required")
	}
	if len(newPassword) < 6 {
		return errors.New("password must be at least 6 characters")
	}

	hash := sha256Hex(token)
	user, err := s.repo.GetUserByResetTokenHash(ctx, hash)
	if err != nil {
		return err
	}
	if user == nil || user.ResetTokenExpires == nil || time.Now().UTC().After(*user.ResetTokenExpires) {
		return errors.New("invalid or expired reset token")
	}

	pwHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(pwHash)
	user.ResetTokenHash = ""
	user.ResetTokenExpires = nil
	return s.repo.UpdateUser(ctx, user)
}

func (s *service) issueResetToken(ctx context.Context, user *domain.User) (*ResetLinkResponse, error) {
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return nil, err
	}
	rawToken := hex.EncodeToString(rawBytes)
	expires := time.Now().UTC().Add(24 * time.Hour)

	user.ResetTokenHash = sha256Hex(rawToken)
	user.ResetTokenExpires = &expires
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	return &ResetLinkResponse{
		Token:     rawToken,
		ResetPath: "/reset-password?token=" + rawToken,
		ExpiresAt: expires,
	}, nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func normalizeRoleIDs(single string, list []string) ([]string, error) {
	seen := make(map[string]bool)
	var out []string
	add := func(raw string) error {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil
		}
		oid, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			return errors.New("invalid role_id: " + id)
		}
		hexID := oid.Hex()
		if !seen[hexID] {
			seen[hexID] = true
			out = append(out, hexID)
		}
		return nil
	}
	for _, r := range list {
		if err := add(r); err != nil {
			return nil, err
		}
	}
	if err := add(single); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *service) ValidateToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}

func (s *service) generateToken(user *domain.User) (string, error) {
	roleIDs := user.EffectiveRoleIDs()
	primaryRole := user.RoleID
	if primaryRole == "" && len(roleIDs) > 0 {
		primaryRole = roleIDs[0]
	}
	claims := Claims{
		UserID:      user.ID.Hex(),
		RoleID:      primaryRole,
		RoleIDs:     roleIDs,
		IsSuperuser: user.IsInitialAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

func (s *service) GetAllRoles(ctx context.Context) ([]domain.Role, error) {
	return s.repo.GetAllRoles(ctx)
}

func (s *service) CreateRole(ctx context.Context, role *domain.Role) error {
	if role.Name == "" {
		return errors.New("role name is required")
	}
	return s.repo.CreateRole(ctx, role)
}

func (s *service) UpdateRole(ctx context.Context, role *domain.Role) error {
	if role.ID.IsZero() {
		return errors.New("role id is required for update")
	}
	return s.repo.UpdateRole(ctx, role)
}

func (s *service) DeleteRole(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid role id")
	}
	return s.repo.DeleteRole(ctx, oid)
}

func (s *service) GetAllUsers(ctx context.Context) ([]domain.User, error) {
	users, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i].PasswordHash = ""
		users[i].RoleIDs = users[i].EffectiveRoleIDs()
	}
	return users, nil
}

func (s *service) DeleteUser(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user id")
	}
	return s.repo.DeleteUser(ctx, oid)
}

func (s *service) GetStats(ctx context.Context) (map[string]int64, error) {
	userCount, _ := s.repo.CountUsers(ctx)
	roleCount, _ := s.repo.CountRoles(ctx)
	collCount, _ := s.collRepo.CountCollections(ctx)
	
	colls, _ := s.collRepo.FindAll(ctx)
	var recordCount int64
	for _, c := range colls {
		count, _ := s.recordRepo.CountRecords(ctx, c.Slug)
		recordCount += count
	}

	return map[string]int64{
		"users":       userCount,
		"roles":       roleCount,
		"collections": collCount,
		"records":     recordCount,
	}, nil
}
