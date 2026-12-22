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
	return EmptyLast(q, column).OrderByDirection(column, direction)
}

// EmptyLast puts rows with no value in column after the rest. Sort the others with a further order.
func EmptyLast[Q orderable[Q]](q Q, column string) Q {
	return q.OrderByRaw("case when " + column + " is null then 1 else 0 end")
}

// UnmatchedLast puts rows with no row in table meeting the condition after the rest. Both must come from code.
func UnmatchedLast[Q orderable[Q]](q Q, table, condition string) Q {
	return q.OrderByRaw("case when exists (select 1 from " + table + " where " + condition + ") then 0 else 1 end")
}
