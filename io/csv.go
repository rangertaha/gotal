// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package io

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/tick"
)

// CSV reads a file with a header. Columns with numbers are fields of the ticks,
// empty cells and text are left out.
func CSV(path string, opts ...Option) Source { return newSource(path, opts, readCSV) }

func readCSV(s *source, in io.Reader, row func(gotal.Tick) bool) error {
	r := csv.NewReader(in)
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("reading the header: %w", err)
	}
	header[0] = strings.TrimPrefix(header[0], "\ufeff") // Excel starts files with it
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}
	at := slices.IndexFunc(header, func(h string) bool { return strings.EqualFold(h, s.timeColumn) })
	if at < 0 {
		return fmt.Errorf("there is no column %q, only %s", s.timeColumn, strings.Join(header, ", "))
	}
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		t, err := s.parseTime(record[at])
		if err != nil {
			line, _ := r.FieldPos(at)
			return fmt.Errorf("line %d: %s is %q, %w", line, header[at], record[at], err)
		}
		fields := map[string]float64{}
		for i, cell := range record {
			if v, ok := number(cell); ok && i != at {
				fields[strings.ToLower(header[i])] = v
			}
		}
		if !row(tick.NewTick(t, s.duration, fields, nil, nil)) {
			return nil
		}
	}
}
