package orm

import (
	"fmt"
	"strings"
)

type Condition struct {
	Column   string
	Operator string
	Value    any
}

type Ordering struct {
	Column     string
	Descending bool
}

// QuerySet is an immutable SQL query builder. Each chain operation returns a copy.
type QuerySet struct {
	dialect    Dialect
	table      string
	columns    []string
	conditions []Condition
	orderings  []Ordering
	limit      int
	offset     int
}

func From(dialect Dialect, table string) QuerySet {
	return QuerySet{dialect: dialect, table: table}
}

func (q QuerySet) Select(columns ...string) QuerySet {
	q.columns = append([]string(nil), columns...)
	return q
}

func (q QuerySet) Where(column, operator string, value any) QuerySet {
	q.conditions = append(append([]Condition(nil), q.conditions...), Condition{
		Column: column, Operator: strings.ToUpper(strings.TrimSpace(operator)), Value: value,
	})
	return q
}

func (q QuerySet) OrderBy(column string, descending bool) QuerySet {
	q.orderings = append(append([]Ordering(nil), q.orderings...), Ordering{Column: column, Descending: descending})
	return q
}

func (q QuerySet) Limit(limit int) QuerySet {
	q.limit = limit
	return q
}

func (q QuerySet) Offset(offset int) QuerySet {
	q.offset = offset
	return q
}

// Compile returns parameterized SQL and arguments. Identifiers are quoted by the
// dialect; values are always bound parameters and never interpolated into SQL.
func (q QuerySet) Compile() (string, []any, error) {
	if q.dialect == nil {
		return "", nil, fmt.Errorf("query dialect is required")
	}
	if strings.TrimSpace(q.table) == "" {
		return "", nil, fmt.Errorf("query table is required")
	}
	if q.limit < 0 || q.offset < 0 {
		return "", nil, fmt.Errorf("limit and offset cannot be negative")
	}
	columns := q.columns
	if len(columns) == 0 {
		columns = []string{"*"}
	}
	quoted := make([]string, len(columns))
	for i, column := range columns {
		if column == "*" {
			quoted[i] = "*"
		} else {
			quoted[i] = q.dialect.QuoteIdentifier(column)
		}
	}
	var b strings.Builder
	b.WriteString("SELECT ")
	b.WriteString(strings.Join(quoted, ", "))
	b.WriteString(" FROM ")
	b.WriteString(q.dialect.QuoteIdentifier(q.table))

	args := make([]any, 0, len(q.conditions))
	for i, condition := range q.conditions {
		switch condition.Operator {
		case "=", "!=", "<>", ">", ">=", "<", "<=", "LIKE", "IN", "IS", "IS NOT":
		default:
			return "", nil, fmt.Errorf("unsupported query operator %q", condition.Operator)
		}
		if i == 0 {
			b.WriteString(" WHERE ")
		} else {
			b.WriteString(" AND ")
		}
		b.WriteString(q.dialect.QuoteIdentifier(condition.Column))
		b.WriteString(" ")
		b.WriteString(condition.Operator)
		b.WriteString(" ")
		b.WriteString(q.dialect.Placeholder(len(args) + 1))
		args = append(args, condition.Value)
	}
	for i, ordering := range q.orderings {
		if i == 0 {
			b.WriteString(" ORDER BY ")
		} else {
			b.WriteString(", ")
		}
		b.WriteString(q.dialect.QuoteIdentifier(ordering.Column))
		if ordering.Descending {
			b.WriteString(" DESC")
		} else {
			b.WriteString(" ASC")
		}
	}
	if q.limit > 0 {
		b.WriteString(fmt.Sprintf(" LIMIT %d", q.limit))
	}
	if q.offset > 0 {
		b.WriteString(fmt.Sprintf(" OFFSET %d", q.offset))
	}
	return b.String(), args, nil
}
