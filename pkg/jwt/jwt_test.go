package jwt_test

import (
	"testing"
	"time"

	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

func TestRS256_GenerateAndParseToken(t *testing.T) {
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("failed to generate RSA keypair: %v", err)
	}

	mgr := jwt.NewRSAManager(privKey, pubKey, "https://api.madeprinting.com", "https://api.madeprinting.com")

	payload := jwt.TokenPayload{
		UserID:   "user-123",
		Email:    "kasir@madeprinting.com",
		Name:     "Budi Santoso",
		Role:     "CASHIER",
		RoleID:   "role-cashier",
		Duration: 1 * time.Hour,
	}

	tokenStr, err := mgr.GenerateToken(payload)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims, err := mgr.ParseToken(tokenStr)
	if err != nil {
		t.Fatalf("failed to parse valid token: %v", err)
	}

	if claims.Subject != payload.UserID || claims.UserID != payload.UserID {
		t.Errorf("expected subject %s, got %s", payload.UserID, claims.Subject)
	}
	if claims.Email != payload.Email {
		t.Errorf("expected Email %s, got %s", payload.Email, claims.Email)
	}
	if claims.Role != payload.Role {
		t.Errorf("expected Role %s, got %s", payload.Role, claims.Role)
	}
	if claims.RoleID != payload.RoleID {
		t.Errorf("expected RoleID %s, got %s", payload.RoleID, claims.RoleID)
	}
}

func TestRS256_ExpiredToken(t *testing.T) {
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("failed to generate RSA keypair: %v", err)
	}

	mgr := jwt.NewRSAManager(privKey, pubKey, "iss", "aud")

	payload := jwt.TokenPayload{
		UserID:   "user-123",
		Duration: -1 * time.Second,
	}

	tokenStr, err := mgr.GenerateToken(payload)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = mgr.ParseToken(tokenStr)
	if err == nil {
		t.Fatalf("expected error for expired token, got nil")
	}
}
