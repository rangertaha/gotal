// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/indicators"
)

// docs/indicators.md is written with: make docs
func TestDocs(t *testing.T) {
	const file = "../../docs/indicators.md"
	var b strings.Builder
	fmt.Fprintf(&b, "# Indicators\n\nAll %d indicators, by group. `make docs` writes this page.\n", len(gotal.List()))
	b.WriteString("\nThe input is the series an indicator reads, and the options are listed with their\ndefaults. All of them have the `name` option too.\n")
	for _, g := range gotal.Groups() {
		fmt.Fprintf(&b, "\n## %s\n\n| Id | Description | Input | Options |\n| --- | --- | --- | --- |\n", strings.ToUpper(g[:1])+g[1:])
		for _, id := range gotal.Group(g) {
			d, _ := indicators.Lookup(id)
			var opts []string
			for _, p := range d.Params {
				opts = append(opts, fmt.Sprintf("%s=%v", p.Name, p.Default))
			}
			doc := strings.NewReplacer("|", "\\|", "<", "&lt;", "*", "\\*", "_", "\\_").Replace(d.Doc)
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.ID, strings.TrimSuffix(doc, "."), strings.Join(d.Series, ", "), strings.Join(opts, ", "))
		}
	}
	if *update {
		if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != b.String() {
		t.Errorf("docs/indicators.md is old, run make docs (%v)", err)
	}
}
