// Package filtertest provides an in-memory filter.Table for tests of the
// packages that drive tables (guard, engine).
package filtertest

import (
	"context"
	"fmt"
	"reflect"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Log records the operations of several fakes in the order they happened.
type Log struct {
	Ops []string
}

func (l *Log) add(format string, args ...any) {
	if l != nil {
		l.Ops = append(l.Ops, fmt.Sprintf(format, args...))
	}
}

// Table is a filter.Table whose kernel state is the Present field.
type Table struct {
	Kind netengine.BackendKind
	Log  *Log
	// Present is what the fake kernel holds; nil means nothing.
	Present *plan.Table
	// Unhooked stands for netd flushing its built-in chains: the chains are
	// there, the jumps into them are not, until the next Replace or Update.
	Unhooked bool
	// Errors returned by the operations; nil succeeds.
	Unavailable, ReplaceErr, UpdateErr, RemoveErr error
	Counted                                       netengine.GuardCounters
}

func (t *Table) Backend() netengine.BackendKind { return t.Kind }

func (t *Table) Available(context.Context) error { return t.Unavailable }

func (t *Table) Replace(_ context.Context, p plan.Table) error {
	t.Log.add("%s replace %s", t.Kind, p.Name)
	if t.ReplaceErr != nil {
		return t.ReplaceErr
	}
	t.Present, t.Unhooked = &p, false
	return nil
}

func (t *Table) Update(_ context.Context, p plan.Table) error {
	t.Log.add("%s update %s", t.Kind, p.Name)
	if t.UpdateErr != nil {
		return t.UpdateErr
	}
	t.Present, t.Unhooked = &p, false
	return nil
}

func (t *Table) Matches(_ context.Context, p plan.Table) (bool, error) {
	if t.Unavailable != nil {
		return false, t.Unavailable
	}
	return t.Present != nil && reflect.DeepEqual(t.Present.Shape(), p.Shape()), nil
}

func (t *Table) Intact(_ context.Context, p plan.Table) (bool, error) {
	if t.Unavailable != nil {
		return false, t.Unavailable
	}
	return t.Present != nil && !t.Unhooked && reflect.DeepEqual(*t.Present, p), nil
}

func (t *Table) Remove(context.Context) error {
	t.Log.add("%s remove", t.Kind)
	if t.RemoveErr != nil {
		return t.RemoveErr
	}
	t.Present = nil
	return nil
}

func (t *Table) Residue(context.Context) ([]string, error) {
	if t.Present == nil {
		return nil, nil
	}
	return []string{fmt.Sprintf("%s table %s", t.Kind, t.Present.Name)}, nil
}

func (t *Table) Counters(context.Context) (netengine.GuardCounters, error) { return t.Counted, nil }

func (t *Table) Describe(context.Context) (string, error) {
	if t.Present == nil {
		return "", nil
	}
	return fmt.Sprintf("table %s\n", t.Present.Name), nil
}
