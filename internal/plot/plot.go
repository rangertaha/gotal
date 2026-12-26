// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package plot draws series as line charts.
package plot

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

// Line is one line of a chart. Bars with NaN are left out.
type Line struct {
	Name   string
	Values []float64
}

// Plot implements gotal.Plot.
type Plot struct {
	plot *plot.Plot
	err  error
}

// New returns a chart of lines over time. Save and Show return the error when
// a line has no values.
func New(title string, x []time.Time, lines []Line) *Plot {
	p := &Plot{plot: plot.New()}
	p.plot.Title.Text = title
	p.plot.X.Tick.Marker = plot.TimeTicks{Format: "2006-01-02\n15:04"}
	var args []any
	for _, l := range lines {
		var pts plotter.XYs
		for i, v := range l.Values {
			if i < len(x) && !math.IsNaN(v) && !math.IsInf(v, 0) {
				pts = append(pts, plotter.XY{X: float64(x[i].UnixNano()) / 1e9, Y: v})
			}
		}
		if len(pts) == 0 {
			p.err = cmp.Or(p.err, fmt.Errorf("plot: %q has no values", l.Name))
			continue
		}
		args = append(args, l.Name, pts)
	}
	if len(lines) == 0 {
		p.err = errors.New("plot: there are no fields to draw")
	}
	p.err = cmp.Or(p.err, plotutil.AddLines(p.plot, args...))
	return p
}

// Save writes the chart to a file, with a size in inches. The extension is the
// format: png, svg, pdf, jpg, tif or eps.
func (p *Plot) Save(path string, width, height int) error {
	if p.err != nil {
		return p.err
	}
	return p.plot.Save(vg.Length(width)*vg.Inch, vg.Length(height)*vg.Inch, path)
}

// Show opens the chart in the default image viewer.
func (p *Plot) Show(width, height int) error {
	f, err := os.CreateTemp("", "gotal-*.png")
	if err != nil {
		return err
	}
	path := f.Name()
	if err := cmp.Or(f.Close(), p.Save(path, width, height)); err != nil {
		_ = os.Remove(path)
		return err
	}
	return viewer(path).Start()
}

func viewer(path string) *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", path)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	}
	return exec.Command("xdg-open", path)
}
