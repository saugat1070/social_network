package posts

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saugat1070/social_network/internal/platform/httpx"
	"github.com/saugat1070/social_network/internal/user"
)

type Handler struct {
	db *pgxpool.Pool
}

type Post struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in struct {
		Body string `json:"body"`
	}
	err := httpx.DecodeJsonBody(w, r, &in)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	post := Post{
		UserID: user.Id(ctx),
		Body:   in.Body,
	}

	err = h.db.QueryRow(ctx,
		`
	insert into posts (user_id,body) values ($1,$2) returning id,created_at
	`,
		post.UserID, post.Body,
	).Scan(&post.ID, &post.CreatedAt)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "post created",
		Status:  http.StatusCreated,
		Data:    post,
	})

}

// list returns one user's posts, newes frist, 20 at most
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := h.db.Query(ctx,
		`
		select id, user_id, body, created_at from posts
		where user_id=(select id from users where username = $1)
		order by created_at desc
		limit 20`,
		r.PathValue("handle"))
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JsonResponse(w, &httpx.JSONResponse{
		Message: "posts retrieved",
		Status:  http.StatusOK,
		Data:    posts,
	})
}
