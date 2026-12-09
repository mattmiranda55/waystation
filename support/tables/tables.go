package tables

import "go.laravel.com/pagination"

// Page is one page of a server-paginated table, in the shape the Vue tables read.
type Page[T any] struct {
	Data    []T `json:"data"`
	Total   int `json:"total"`
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

func From[T, R any](paginator *pagination.Paginator[T], row func(T) R) Page[R] {
	items := paginator.Items()
	rows := make([]R, len(items))
	for i, item := range items {
		rows[i] = row(item)
	}

	return Page[R]{Data: rows, Total: paginator.Total(), Page: paginator.CurrentPage(), PerPage: paginator.PerPage()}
}
