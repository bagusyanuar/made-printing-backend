package domain

import "time"

// TokenPair represents an issued access and refresh token pair.
// RefreshToken is tagged json:"-" so it is strictly delivered via HttpOnly cookie and never exposed in response JSON.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"-"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	ExpiresAt    time.Time `json:"expires_at"`
}
