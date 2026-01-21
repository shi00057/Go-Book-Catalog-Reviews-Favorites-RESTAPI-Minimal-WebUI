package httpapi

import (
	"encoding/json"
	"net/http"

	"bookhub/internal/service"
)

type errorEnvelope struct {
	Error struct {
		Code    string               `json:"code"`
		Message string               `json:"message"`
		Details []service.FieldError `json:"details,omitempty"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(*service.AppError); ok {
		resp := errorEnvelope{}
		resp.Error.Code = appErr.Code
		resp.Error.Message = appErr.Message
		resp.Error.Details = appErr.Details
		writeJSON(w, appErr.Status, resp)
		return
	}
	resp := errorEnvelope{}
	resp.Error.Code = "INTERNAL_ERROR"
	resp.Error.Message = "Internal server error"
	writeJSON(w, http.StatusInternalServerError, resp)
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func invalidJSONError() *service.AppError {
	return &service.AppError{
		Code:    "INVALID_JSON",
		Message: "Invalid JSON payload",
		Status:  http.StatusBadRequest,
	}
}

func unauthorizedError() *service.AppError {
	return &service.AppError{
		Code:    "UNAUTHORIZED",
		Message: "Unauthorized",
		Status:  http.StatusUnauthorized,
	}
}
