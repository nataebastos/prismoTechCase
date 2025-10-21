package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type HttpError struct {
	statusCode   int
	ErrorMessage string            `json:"error"`
	Fields       map[string]string `json:"fields,omitempty"`
}

func (e *HttpError) Error() string {
	return e.ErrorMessage
}

func (e *HttpError) As(err any) bool {
	_, ok := err.(*HttpError)
	return ok
}

func HandleError(w http.ResponseWriter, err error) {
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) {
		switch pgerr.Code {
		case pgerrcode.SerializationFailure, pgerrcode.DeadlockDetected, pgerrcode.StatementCompletionUnknown:
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(&HttpError{
				ErrorMessage: pgerr.Message,
			})
			return
		case pgerrcode.ForeignKeyViolation:
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&HttpError{
				ErrorMessage: pgerr.Message,
			})
			return
		case pgerrcode.UniqueViolation:
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(&HttpError{
				ErrorMessage: pgerr.Message,
			})
			return
		}
	}

	var validatorErr validator.ValidationErrors
	if errors.As(err, &validatorErr) {
		w.WriteHeader(http.StatusBadRequest)
		e := &HttpError{
			ErrorMessage: validatorErr.Error(),
			Fields:       make(map[string]string),
		}

		for _, err := range validatorErr {
			e.Fields[err.Field()] = err.Error()
		}

		json.NewEncoder(w).Encode(e)
		return
	}

	var httpError *HttpError
	if errors.As(err, &httpError) {
		w.WriteHeader(httpError.statusCode)
		json.NewEncoder(w).Encode(httpError)
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(&HttpError{
		ErrorMessage: err.Error(),
	})
}
