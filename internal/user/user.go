package user

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"math/rand"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saugat1070/social_network/internal/platform/httpx"
)

var validaHandle = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Handle string `json:"handle"`
	}

	if err := httpx.DecodeJsonBody(w, r, &in); err != nil || !validaHandle.MatchString(in.Handle) {
		httpx.ErrorResponse(w, http.StatusBadRequest, "handle must be 3 to 20 of a-z, 0-9 and _")
		return
	}

	b := make([]byte, 32)
	rand.Read(b)

	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))

	var id int64
	err := h.db.QueryRow(r.Context(),
		`
		insert into users (handle,token_hash)
		values ($1,$2)
		returning id
		`,
		in.Handle, hash[:],
	).Scan(&id)

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "user created",
		Status:  http.StatusCreated,
		Data: map[string]any{
			"id":    id,
			"token": token,
		},
	})
}

type ctxKey struct{}

func (h *Handler) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		extractToken := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(extractToken, "Bearer ")
		trimmedToken := strings.TrimSpace(token)
		if !ok || trimmedToken == "" {
			httpx.ErrorResponse(w, http.StatusUnauthorized, "missing or invalid authorization header")
			return
		}
		if !ok {
			httpx.ErrorResponse(w, http.StatusUnauthorized, "missing or invalid authorization header")
		}

		hash := sha256.Sum256([]byte(trimmedToken))
		var id int64
		err := h.db.QueryRow(r.Context(),
			`
	select id from users where token_hash = $1
	`, hash[:],
		).Scan(&id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				httpx.ErrorResponse(w, http.StatusUnauthorized, "invalid token")
				return
			} else {
				httpx.ServerError(w, r, err)
			}
		}

		// Add the user ID to the request context
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}

// id returns the id of the user auth let through

func Id(ctx context.Context) int64 {
	id, _ := ctx.Value(ctxKey{}).(int64)
	return id
}
