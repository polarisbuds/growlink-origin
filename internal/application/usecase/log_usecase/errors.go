package log_usecase

import "fmt"

type badRequestError struct{ msg string }

func (e *badRequestError) Error() string { return e.msg }

type notFoundError struct{ msg string }

func (e *notFoundError) Error() string { return e.msg }

func badRequest(msg string) error { return &badRequestError{msg: msg} }

func notFound(msg string) error { return &notFoundError{msg: msg} }

func IsBadRequest(err error) bool {
	_, ok := err.(*badRequestError)
	return ok
}

func IsNotFound(err error) bool {
	_, ok := err.(*notFoundError)
	return ok
}

func wrapRepo(err error) error {
	return fmt.Errorf("ログファイルの取得に失敗しました: %w", err)
}
