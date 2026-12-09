// Package order sorts query results the same way on every database.
package order

import "go.laravel.com/db"

type orderable[Q any] interface {
	OrderByRaw(sql string, args ...any) Q
	OrderByDirection(column string, direction db.Direction) Q
}

// NullsLast sorts by column with empty values last in either direction. Databases disagree on where NULL sorts,
// and the query builder has no clause for it, so this is the one place that writes raw SQL for ordering.
// The column must come from code, never from a request.
func NullsLast[Q orderable[Q]](q Q, column string, direction db.Direction) Q {
	return q.OrderByRaw("case when "+column+" is null then 1 else 0 end").OrderByDirection(column, direction)
}
