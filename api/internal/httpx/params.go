package httpx

import (
	"net/http"
	"strconv"
)

const (
	defaultPage  = 1
	defaultLimit = 10
	maxLimit     = 100
)

// Pagination reads page and limit from the query string and clamps them.
func Pagination(r *http.Request) (int, int, error) {
	page, limit := defaultPage, defaultLimit

	if raw := r.URL.Query().Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, 0, BadRequest("page harus bilangan bulat positif")
		}
		page = n
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, 0, BadRequest("limit harus bilangan bulat positif")
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}
	return page, limit, nil
}
