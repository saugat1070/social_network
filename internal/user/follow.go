package user

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/saugat1070/social_network/internal/platform/httpx"
)

func (h *Handler) target(w http.ResponseWriter, r *http.Request) (int64, bool) {
	var id int64
	ctx := r.Context()
	err := h.db.QueryRow(ctx, `
	select id from users where id = $1 limit 1`,
		r.PathValue("handle")).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return 0, false
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return 0, false
	}

	return id, true

}

// follow make the caller follow the user in the path. Doing it twice is fine
func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userId := r.Context().Value("userId").(int64)
	followee, ok := h.target(w, r)
	if !ok {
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
