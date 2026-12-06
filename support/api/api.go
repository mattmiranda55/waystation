package api

import (
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

const PageSize = 25

type envelope[T any] struct {
	Data T `json:"data"`
}

func Page(r *web.Request, limit int) pagination.Page {
	if limit == 0 {
		limit = PageSize
	}

	return r.Page(limit)
}

func Item[T any](value T) *web.Response {
	return web.JSON(envelope[T]{Data: value})
}

func Created[T any](value T) *web.Response {
	return web.Created(envelope[T]{Data: value})
}

func List[T any](page *pagination.CursorPaginator[T]) *web.Response {
	return web.JSON(page.WithQueryString())
}
