// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package io reads ticks from CSV, JSON and JSON Lines files. Names of fields are
// changed to lower case, the way indicators read them.
package io

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/stream"
	"github.com/rangertaha/gotal/ticker"
)

// Source reads the ticks of a file, all at once or one by one.
type Source interface {
	Ticks() ([]gotal.Tick, error)
	Stream() *stream.Stream
}

// Read returns the series in a .csv, .json, .jsonl or .ndjson file. Its name is
// the name of the file without the extension.
func Read(path string, opts ...Option) (*ticker.Ticker, error) {
	var src Source
	ext := filepath.Ext(path)
	switch strings.ToLower(ext) {
	case ".csv":
		src = CSV(path, opts...)
	case ".json":
		src = JSON(path, opts...)
	case ".jsonl", ".ndjson":
		src = JSONL(path, opts...)
	default:
		return nil, fmt.Errorf("io: %s: can't read %q files, use .csv, .json, .jsonl or .ndjson", path, ext)
	}
	ticks, err := src.Ticks()
	if err != nil {
		return nil, err
	}
	return ticker.New(strings.TrimSuffix(filepath.Base(path), ext), ticker.WithTicks(ticks...))
}

// Option changes how a file is read.
type Option func(*source)

// TimeColumn sets the name of the time column, "time" by default. Case doesn't
// matter.
func TimeColumn(name string) Option { return func(s *source) { s.timeColumn = name } }

// TimeLayouts sets the layouts of the time, see the time package. They are
// tried before the time is read as seconds, milliseconds, microseconds or
// nanoseconds since 1970.
func TimeLayouts(layouts ...string) Option { return func(s *source) { s.layouts = layouts } }

// Duration sets how long a bar is.
func Duration(d time.Duration) Option { return func(s *source) { s.duration = d } }

type source struct {
	path       string
	timeColumn string
	layouts    []string
	duration   time.Duration
	// read calls row for each row of the file until it returns false.
	read func(s *source, r io.Reader, row func(gotal.Tick) bool) error
}

func newSource(path string, opts []Option, read func(*source, io.Reader, func(gotal.Tick) bool) error) Source {
	s := &source{path: path, timeColumn: "time", read: read, layouts: []string{
		time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02", "20060102",
	}}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *source) each(row func(gotal.Tick) bool) error {
	f, err := os.Open(s.path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := s.read(s, f, row); err != nil {
		return fmt.Errorf("io: %s: %w", s.path, err)
	}
	return nil
}

func (s *source) Ticks() ([]gotal.Tick, error) {
	var ticks []gotal.Tick
	err := s.each(func(t gotal.Tick) bool { ticks = append(ticks, t); return true })
	if err != nil {
		return nil, err
	}
	return ticks, nil
}

// Stream reads the file while the ticks are used, in the order of the file.
func (s *source) Stream() *stream.Stream { return stream.Generate(s.path, s.each) }

// number reads a field. NaN and infinite are text, like the symbol NAN.
func number(text string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

var errTime = errors.New("it isn't a time")

func (s *source) parseTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	for _, layout := range s.layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return epoch(n), nil
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil && f > -1e11 && f < 1e11 {
		return time.UnixMicro(int64(f * 1e6)).UTC(), nil
	}
	return time.Time{}, errTime
}

// epoch reads a time since 1970. The size of the number tells the unit: 1e11
// seconds is the year 5138, 1e11 milliseconds is 1973.
func epoch(n int64) time.Time {
	switch size := max(n, -n); {
	case size < 1e11:
		return time.Unix(n, 0).UTC()
	case size < 1e14:
		return time.UnixMilli(n).UTC()
	case size < 1e17:
		return time.UnixMicro(n).UTC()
	}
	return time.Unix(0, n).UTC()
}
