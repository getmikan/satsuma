package filter

import (
	"context"
	"fmt"
	"strings"
)

// DescribeAll renders label's table on every backend that has it and says
// "<label> table: none" when none has, so the table name appears in the
// output exactly when the table exists. Backends that do not work here are
// listed with the reason.
func DescribeAll(ctx context.Context, label string, tables []Table) (string, error) {
	var b strings.Builder
	found := false
	for _, t := range tables {
		if err := t.Available(ctx); err != nil {
			fmt.Fprintf(&b, "%s on %s: unavailable (%v)\n", label, t.Backend(), err)
			continue
		}
		text, err := t.Describe(ctx)
		if err != nil {
			return "", err
		}
		if text != "" {
			found = true
			fmt.Fprintf(&b, "%s on %s:\n%s", label, t.Backend(), text)
		}
	}
	if !found {
		fmt.Fprintf(&b, "%s table: none\n", label)
	}
	return b.String(), nil
}
