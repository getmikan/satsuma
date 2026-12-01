package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
)

// VerifyClean lists what of satsuma_proxy, its rules and its routes is still
// in the kernel, on every backend. The guard is not residue.
func (e *Engine) VerifyClean(ctx context.Context) (netengine.Residue, error) {
	comps, err := e.components()
	if err != nil {
		return netengine.Residue{}, err
	}
	tables, errs := e.proxyTables(ctx, comps)
	if err := errors.Join(errs...); err != nil {
		return netengine.Residue{}, err
	}
	var items []string
	for _, t := range tables {
		residue, err := t.Residue(ctx)
		if err != nil {
			return netengine.Residue{}, err
		}
		items = append(items, residue...)
	}
	routing, err := comps.router.Residue()
	if err != nil {
		return netengine.Residue{}, err
	}
	return netengine.Residue{Items: append(items, routing...)}, nil
}

// Describe renders the Satsuma tables, chains, rules and sets of every
// backend, rules 7998-8003 and the routes of tables 2024 and 2025.
func (e *Engine) Describe(ctx context.Context) (string, error) {
	comps, err := e.components()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "backend: %s (probed: %t)\n", e.backend, e.probed)
	if e.applied != nil {
		fmt.Fprintf(&b, "applied mode: %s\n", e.applied.plan.Mode)
	}
	proxyText, err := filter.DescribeAll(ctx, "proxy", e.allProxyTables(comps))
	if err != nil {
		return "", err
	}
	b.WriteString(proxyText)
	guardText, err := comps.guard.Describe(ctx)
	if err != nil {
		return "", err
	}
	b.WriteString(guardText)
	routing, err := comps.router.Describe()
	if err != nil {
		return "", err
	}
	b.WriteString(routing)
	return b.String(), nil
}
