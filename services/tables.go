package services

import (
	"sync"

	"app/poker"
)

type Tables struct {
	mu     sync.Mutex
	tables map[int64]*poker.Table
}

func NewTables() *Tables {
	return &Tables{tables: map[int64]*poker.Table{}}
}

// With holds the lock while fn runs, so fn must not keep the table...
func (t *Tables) With(id int64, fn func(table *poker.Table) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	table, ok := t.tables[id]
	if !ok {
		table = &poker.Table{ID: id}
		t.tables[id] = table
	}

	return fn(table)
}
