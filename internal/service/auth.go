package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"gofund/internal/domain"
	"strings"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	CreateUserWithWallet(ctx context.Context, username, passwordHash string) (domain.User, domain.Wallet, error) 
	GetUserByUsername(ctx context.Context, username string) (domain.User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) 
	SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) 
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RotateRefreshToken(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, newExpiresAt time.Time) error
}

type AuthService struct {
	repo AuthRepository
	jwtSecret []byte
	accessTTL time.Duration
	refreshTTL time.Duration
}

func NewAuthService(repo AuthRepository, jwtSecret string) *AuthService {
	return &AuthService{
		repo: repo,
		jwtSecret: []byte(jwtSecret),
		accessTTL: 15 * time.Minute,
		refreshTTL: 7 * 24 * time.Hour,
	}
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateRandomToken() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func (s *AuthService) generateAccessToken(userID uuid.UUID) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject: userID.String(),
		IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.jwtSecret)
}

func (s *AuthService) issueTokens(ctx context.Context, userID uuid.UUID) (domain.TokenPair, error) {
	accessToken, err := s.generateAccessToken(userID)
	if err != nil {
		return domain.TokenPair{}, err
	}

	rawRefresh, err := generateRandomToken()

	if err != nil {
		return domain.TokenPair{}, err
	}

	err = s.repo.SaveRefreshToken(ctx, userID, hashToken(rawRefresh), time.Now().Add(s.refreshTTL))
	if err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken: accessToken,
		RefreshToken: rawRefresh,
	}, nil
}



func (s *AuthService) Register(ctx context.Context, req domain.AuthRequest) (domain.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)

	if username == "" || len(req.Password) < 6 {
		return domain.AuthResponse{}, fmt.Errorf("%w: username is required and password must be at least 6 characters", domain.ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		return domain.AuthResponse{}, err
	}

	user, wallet, err := s.repo.CreateUserWithWallet(ctx, username, string(hash))

	if err != nil {
		return domain.AuthResponse{}, err
	}

	tokens, err := s.issueTokens(ctx, user.ID)

	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{
		User: user,
		Wallet: &wallet,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req domain.AuthRequest) (domain.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return domain.AuthResponse{}, fmt.Errorf("%w: username and password are required", domain.ErrInvalidInput)
	}

	user, err := s.repo.GetUserByUsername(ctx, username)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.AuthResponse{}, domain.ErrInvalidCredentials
		}
		return domain.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return domain.AuthResponse{}, domain.ErrInvalidCredentials
	}

	tokens, err := s.issueTokens(ctx, user.ID)

	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{
		User: user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (domain.TokenPair, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return domain.TokenPair{}, domain.ErrInvalidToken
	}

	oldHash := hashToken(rawRefreshToken)
	rt, err := s.repo.GetRefreshTokenByHash(ctx, oldHash)
	if err != nil {
		return domain.TokenPair{}, err
	}

	if rt.Revoked || time.Now().After(rt.ExpiresAt) {
		return domain.TokenPair{}, domain.ErrInvalidToken
	}

	newRawRefresh, err := generateRandomToken()
	if err != nil {
		return domain.TokenPair{}, err
	}

	newHash := hashToken(newRawRefresh)
	newExpiresAt := time.Now().Add(s.refreshTTL)

	if err := s.repo.RotateRefreshToken(ctx, oldHash, rt.UserID, newHash, newExpiresAt); err != nil {
		return domain.TokenPair{}, err
	}

	accessToken, err := s.generateAccessToken(rt.UserID)
	if err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRawRefresh,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) (error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return domain.ErrInvalidToken
	}

	return s.repo.RevokeRefreshToken(ctx, hashToken(rawRefreshToken))
}


func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *AuthService) VerifyAccessToken(tokenString string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrInvalidToken
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid || claims.Subject == "" {
		return uuid.UUID{}, domain.ErrInvalidToken
	}

	userID, err := uuid.Parse(claims.Subject)

	if err != nil {
		return uuid.UUID{}, domain.ErrInvalidToken
	}
	return userID, nil
}


