package feed

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saugat1070/social_network/internal/platform/httpx"
	"github.com/saugat1070/social_network/internal/user"
)

type Post struct {
	Id        string    `json:"id"`
	UserId    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	FullName  string    `json:"full_name"`
	Username  string    `json:"username"`
}

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

// list returns a page of  home feed, newest first, for the given user.

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	page, _ := strconv.Atoi(query.Get("page"))

	if limit < 1 {
		limit = 20
	}
	if page < 1 {
		page = 1
	}
	limit = min(limit, 100)
	offset := (page - 1) * limit
	rows, _ := h.db.Query(ctx,
		`select p.id, p.user_id, p.body, p.created_at, u.full_name, u.username
		from follows f
		join posts p on f.followee_id = p.user_id
		join users u on u.id = p.user_id
		where f.follower_id = $1
		order by p.created_at desc
		limit $2 offset $3
		`, user.Id(ctx), limit, offset)
	posts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "home feed",
		Status:  http.StatusOK,
		Data:    posts,
	})
}
