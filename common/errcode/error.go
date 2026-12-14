// Package errcode lets services describe failures without importing HTTP packages.
package errcode

import (
	"context"
	"errors"
	"fmt"

	"example.com/go-api-starter/common/code"
)

type Error struct {
	code  int
	cause error
}

func New(result int) *Error               { return &Error{code: result} }
func Wrap(result int, cause error) *Error { return &Error{code: result, cause: cause} }
func (e *Error) Error() string            { return fmt.Sprintf("application error %d", e.code) }
func (e *Error) Unwrap() error            { return e.cause }

// Code 保留显式的业务映射。未分类的底层错误统一视为内部错误。
func Code(err error) int {
	var e *Error
	switch {
	case errors.As(err, &e) && e != nil && e.code > 0:
		return e.code
	case errors.Is(err, context.DeadlineExceeded):
		return code.Timeout
	default:
		return code.InternalError
	}
}
