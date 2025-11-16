package apierror

import (
	"net/http"
)

type ErrResource string

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

type AppError struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewTeamExistsError() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    "TEAM_EXISTS",
		Message: "team_name already exists",
	}
}

func NewPRExistsError() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    "PR_EXISTS",
		Message: "PR id already exists",
	}
}

func NewPRMergedError() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    "PR_MERGED",
		Message: "cannot reassign on merged PR",
	}
}

func NewNotFoundError() *AppError {
	return &AppError{
		Status:  http.StatusNotFound,
		Code:    "NOT_FOUND",
		Message: "resource not found",
	}
}

func NewNotAuthorizedError() *AppError {
	return &AppError{
		Status:  http.StatusUnauthorized,
		Code:    "NOT_AUTHORIZED",
		Message: "not authorized",
	}
}

func NewNotAssignedError() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    "NOT_ASSIGNED",
		Message: "reviewer is not assigned to this PR",
	}
}

func NewNoCandidateError() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    "NO_CANDIDATE",
		Message: "no active replacement candidate in team",
	}
}

func NewBadRequestError() *AppError {
	return &AppError{
		Status:  http.StatusBadRequest,
		Code:    "BAD_REQUEST",
		Message: "bad request",
	}
}
