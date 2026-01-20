package apperrors

import "fmt"

var (
	ErrDBNotConnected = fmt.Errorf("database is not connected")
	ErrDBNotAvailable = fmt.Errorf("database is not available")
	ErrNotFound = fmt.Errorf("entity not found")
	ErrConflict = fmt.Errorf("conflict: entity already exists")
)

type RepoError struct {
	Operation string
	Err error
}

func (e *RepoError) Error() string {
	return fmt.Sprintf("Repo %s: %v", e.Operation, e.Err)
}

func (e *RepoError) Unwrap() error {
	return e.Err
}
var (
	ErrInvalidRequest = fmt.Errorf("database is not connected")
)

type ValidationError struct {
	Field string
	Message string
}

func (e *ValidationError) Error() string {
	if (e.Field == "") {
		return e.Message
	}
	return fmt.Sprintf("Validation for field %s: error %s", e.Field, e.Message)
}