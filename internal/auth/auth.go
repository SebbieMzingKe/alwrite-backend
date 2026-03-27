package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const bcryptCost = 12

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)

	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(b), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func GenerateToken() (raw, hashed string, err error) {
	b := make([]byte, 32)

	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("gennerate token: %w", err)
	}

	raw = hex.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	hashed = hex.EncodeToString(h[:])
	return raw, hashed, nil
}

func HashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func GenerateOTPCode() (string, error) {
	const digits = "0123456789"
	code := make([]byte, 6)

	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))

		if err != nil {
			return "", err
		}

		code[i] = digits[n.Int64()]
	}

	return string(code), nil
}

func CodeExpiry() time.Time {
	return time.Now().Add(15 * time.Minute)
}

type GoogleOIDC struct {
	cfg *oauth2.Config
}

func NewGoogleOIDC(clientID, clientSecret, redirectURL string) *GoogleOIDC {
	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}

	return &GoogleOIDC{cfg: cfg}
}

func (g *GoogleOIDC) AuthURL(state string) string {
	return g.cfg.AuthCodeURL(state, oauth2.AccessTypeOnline)
}

func (g *GoogleOIDC) ExchangeCode(ctx context.Context, code string) (oauth2.Token, error) {
	token, err := g.cfg.Exchange(ctx, code)
	if err != nil {
		return oauth2.Token{}, err
	}
	return *token, nil
}

func (g *GoogleOIDC) UserInfo(ctx context.Context, token *oauth2.Token) (email, name, picture string, err error) {
	client := g.cfg.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")

	if err != nil {
		return "", "", "", fmt.Errorf("userinfo: %w", err)
	}

	defer resp.Body.Close()

	var info struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := ReadJSON(resp.Body, &info); err != nil {
		return "", "", "", err
	}

	return info.Email, info.Name, info.Picture, nil
}
