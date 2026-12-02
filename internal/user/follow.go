package user

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/saugat1070/social_network/internal/platform/httpx"
)

func (h *Handler) target(w http.ResponseWriter, r *http.Request) (string, bool) {
	var id string
	ctx := r.Context()
	fmt.Println("id:", r.PathValue("id"))
	err := h.db.QueryRow(ctx, `
	select id from users where id = $1 limit 1`,
		r.PathValue("id")).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.ErrorResponse(w, http.StatusNotFound, "user is not found")
		return "", false
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return "", false
	}

	return id, true

}

// follow make the caller follow the user in the path. Doing it twice is fine
func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userId := Id(ctx)
	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	if userId == followee {
		httpx.ErrorResponse(w, http.StatusBadRequest, "you cannot follow yourself")
		return
	}

	_, err := h.db.Exec(ctx,
		`insert into follows (follower_id, followee_id) values ($1, $2) on conflict do nothing`,
		userId, followee)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "you are following the user",
		Status:  http.StatusNoContent,
		Data:    nil,
	})
}

func (h *Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	_, err := h.db.Exec(ctx,
		`delete from follows
		where follower_id = $1 and followee_id = $2
		`,
		Id(ctx), followee,
	)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "you successfully unfollow the user",
	})
}
