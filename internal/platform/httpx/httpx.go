package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type JSONResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Error   string `json:"error,omitempty"`
}

func JsonResponse(w http.ResponseWriter, data *JSONResponse) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(data.Status)
	json.NewEncoder(w).Encode(data)
}

// Error writes {"error": msg} with the given status.
func ErrorResponse(w http.ResponseWriter, status int, message string) {
	JsonResponse(w,
		&JSONResponse{
			Message: message,
			Status:  status,
			Error:   message,
		},
	)
}

// ServerError logs err and answers 500, without telling the client what broke.
func ServerError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method: ", r.Method, "path: ", r.URL.Path, "error: ", err)
	ErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
}

func DecodeJsonBody(w http.ResponseWriter, r *http.Request, data any) error {
	return json.NewDecoder(r.Body).Decode(data)
}
