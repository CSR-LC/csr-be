package handlers

import (
	"net/http"
	"time"

	"github.com/go-openapi/strfmt"

	"github.com/CSR-LC/csr-be/internal/generated/swagger/models"
)

func utcDateTime(t time.Time) *strfmt.DateTime {
	value := strfmt.DateTime(t.UTC())
	return &value
}

func buildErrorPayload(code int32, msg string, details string) *models.SwaggerError {
	if msg == "" {
		msg = "An error occurred"
	}
	return &models.SwaggerError{
		Code:    &code,
		Message: &msg,
		Details: details, // optional field for raw err messages
	}
}

func buildInternalErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusInternalServerError, msg, details)
}

func buildExFailedErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusExpectationFailed, msg, details)
}

func buildConflictErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusConflict, msg, details)
}

func buildNotFoundErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusNotFound, msg, details)
}

func buildForbiddenErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusForbidden, msg, details)
}

func buildBadRequestErrorPayload(msg string, details string) *models.SwaggerError {
	return buildErrorPayload(http.StatusBadRequest, msg, details)
}
