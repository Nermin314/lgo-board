// Package tokens issues API tokens and authenticates API requests with
// them.
package tokens

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// User returns the user whose token the request's bearer header carries, or
// nil.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}
	t, err := model.Query[models.APIToken]().WhereEq("token_hash", models.HashToken(token)).With("user").First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Note use at most once a minute: a write on every request makes reads
	// queue behind it (SQLite has one writer), for a value nobody needs to
	// the second.
	now := date.Now(r)
	if t.LastUsedAt == nil || now.Sub(*t.LastUsedAt) >= time.Minute {
		_ = model.Update(r, &t, db.Values{"last_used_at": &now})
	}

	return t.User, nil
}

// NewToken is the request for a token: the account's credentials and a name
// for the token, such as the script that will use it.
type NewToken struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

// Issued is a new token. The token is shown once and can't be read again.
type Issued struct {
	Token string `json:"token"`
	Name  string `json:"name"`
}

// Store issues a token for the account the credentials belong to.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(5)
	key := "api-token:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many attempts. Please try again in a minute."))
		}
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err != nil || !hash.Check(form.Password, user.Password) {
		_ = rate.Hit(r, key, limit)
		return web.Invalid("email", "These credentials do not match our records.")
	}
	_ = rate.Clear(r, key)

	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := "brd_" + hex.EncodeToString(raw)
	t := models.APIToken{UserID: user.ID, Name: form.Name, TokenHash: models.HashToken(token)}
	if err := model.Create(r, &t); err != nil {
		return web.Fail(err)
	}

	return web.Created(Issued{Token: token, Name: t.Name})
}
