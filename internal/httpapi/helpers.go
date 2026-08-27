package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"yunbian-xunhang/internal/domain"
)

func queryID(r *http.Request, name, prefix string) (domain.ID, error) {
	return domain.ParseID(r.URL.Query().Get(name), prefix)
}
func pathID(r *http.Request, name, prefix string) (domain.ID, error) {
	return domain.ParseID(r.PathValue(name), prefix)
}
func actor(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("X-Actor"))
	if value == "" {
		return "控制台用户"
	}
	return value
}
func revision(r *http.Request) domain.Revision {
	value := strings.Trim(strings.TrimSpace(r.Header.Get("If-Match")), "\"")
	parsed, _ := strconv.ParseInt(value, 10, 64)
	return domain.Revision(parsed)
}
func pageLimit(r *http.Request) int {
	value, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if value <= 0 || value > 500 {
		return 100
	}
	return value
}
