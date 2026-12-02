package user

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/saugat1070/social_network/internal/auth"
	"github.com/saugat1070/social_network/internal/platform/httpx"
)

var validUsername = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// dummyHash is compared against when a login names an unknown user, so that
// the response time doesn't reveal which usernames/emails exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type Handler struct {
	db  *pgxpool.Pool
	jwt *auth.JWT
}

func New(db *pgxpool.Pool, jwt *auth.JWT) *Handler {
	return &Handler{db: db, jwt: jwt}
}

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateUser registers a new account: POST /create
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}
	if err := httpx.DecodeJsonBody(w, r, &in); err != nil {
		httpx.ErrorResponse(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.FullName = strings.TrimSpace(in.FullName)

	switch {
	case !validUsername.MatchString(in.Username):
		httpx.ErrorResponse(w, http.StatusBadRequest, "username must be 3 to 20 of a-z, 0-9 and _")
		return
	case !validEmail(in.Email):
		httpx.ErrorResponse(w, http.StatusBadRequest, "email is invalid")
		return
	case len(in.Password) < 8 || len(in.Password) > 72: // bcrypt only uses the first 72 bytes
		httpx.ErrorResponse(w, http.StatusBadRequest, "password must be 8 to 72 characters")
		return
	case in.FullName == "":
		httpx.ErrorResponse(w, http.StatusBadRequest, "full_name is required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	u := User{Username: in.Username, Email: in.Email, FullName: in.FullName}
	err = h.db.QueryRow(r.Context(), `
		insert into users (username, email, password_hash, full_name)
		values ($1, $2, $3, $4)
		returning id, created_at`,
		u.Username, u.Email, string(hash), u.FullName,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			httpx.ErrorResponse(w, http.StatusConflict, "username or email already taken")
			return
		}
		httpx.ServerError(w, r, err)
		return
	}

	h.respondWithToken(w, r, http.StatusCreated, "user created", u)
}

// Login exchanges a username-or-email and password for a JWT: POST /login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Identifier string `json:"identifier"` // username or email
		Password   string `json:"password"`
	}
	if err := httpx.DecodeJsonBody(w, r, &in); err != nil {
		httpx.ErrorResponse(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	in.Identifier = strings.ToLower(strings.TrimSpace(in.Identifier))
	if in.Identifier == "" || in.Password == "" {
		httpx.ErrorResponse(w, http.StatusBadRequest, "identifier and password are required")
		return
	}

	var u User
	var hash string
	err := h.db.QueryRow(r.Context(), `
		select id, username, email, full_name, created_at, password_hash
		from users
		where username = $1 or email = $1
		limit 1`,
		in.Identifier,
	).Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(in.Password))
		httpx.ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)); err != nil {
		httpx.ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	h.respondWithToken(w, r, http.StatusOK, "login successful", u)
}

func (h *Handler) respondWithToken(w http.ResponseWriter, r *http.Request, status int, msg string, u User) {
	token, exp, err := h.jwt.Issue(u.ID, u.Username, u.Email)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: msg,
		Status:  status,
		Data: map[string]any{
			"user":         u,
			"access_token": token,
			"token_type":   "Bearer",
			"expires_at":   exp,
		},
	})
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254
}

type ctxKey struct{}

// Auth requires a valid "Authorization: Bearer <jwt>" header and puts the
// user's id into the request context.
func (h *Handler) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			httpx.ErrorResponse(w, http.StatusUnauthorized, "missing or invalid authorization header")
			return
		}

		claims, err := h.jwt.Parse(token)
		if err != nil {
			httpx.ErrorResponse(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims.Subject)))
	}
}

// Id returns the id (UUID) of the user that Auth let through.
func Id(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}
