package commands

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"

	"app/handlers/posts"
	"app/models"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

type APIToken struct{}

func (*APIToken) Name() string        { return "api:token" }
func (*APIToken) Description() string { return "Issue or rotate a local API user's bearer token" }

func (*APIToken) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The API user's email address", Required: true}}
}

func (*APIToken) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(c.Args[0]))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return errors.New("enter a valid email address")
	}
	tokenBytes, err := randomSecret()
	if err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)
	digest := posts.DigestToken(token)
	passwordBytes, err := randomSecret()
	if err != nil {
		return err
	}
	password, err := hash.Make(ctx, hex.EncodeToString(passwordBytes))
	if err != nil {
		return err
	}
	_, err = model.Upsert(ctx, []models.User{{Name: email, Email: email, Password: password, APIToken: &digest}}, []string{"email"}, "api_token")
	if err != nil {
		return err
	}
	c.Line(token)
	return nil
}

func randomSecret() ([]byte, error) {
	buf := make([]byte, 32)
	_, err := rand.Read(buf)
	return buf, err
}
