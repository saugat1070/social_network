package user

import (
	"crypto/sha256"
	"encoding/base64"
	"math/rand"
	"net/http"
	"regexp"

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
