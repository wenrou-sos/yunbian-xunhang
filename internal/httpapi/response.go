package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"yunbian-xunhang/internal/domain"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}
type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if value != nil {
		_ = json.NewEncoder(w).Encode(value)
	}
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	body := errorBody{Code: "internal", Message: "服务器暂时无法完成操作"}
	var business *domain.Error
	if errors.As(err, &business) {
		body.Code = string(business.Code)
		body.Message = business.Message
		body.Details = business.Details
		switch business.Code {
		case domain.CodeInvalid:
			status = 400
		case domain.CodeNotFound:
			status = 404
		case domain.CodeForbidden:
			status = 403
		case domain.CodeConflict, domain.CodeInvalidState, domain.CodeRevisionConflict, domain.CodeWeatherBlocked, domain.CodeCapability:
			status = 409
		}
	}
	writeJSON(w, status, errorEnvelope{Error: body})
}
func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return domain.NewError(domain.CodeInvalid, "请求正文不能为空")
		}
		return domain.NewError(domain.CodeInvalid, "请求 JSON 格式无效")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return domain.NewError(domain.CodeInvalid, "请求正文只能包含一个 JSON 对象")
	}
	return nil
}
