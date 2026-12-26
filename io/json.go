// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package io

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/tick"
)

// JSON reads a file with a list of objects. Numbers, also when they are written
// as text, are fields of the ticks. Other values are left out.
func JSON(path string, opts ...Option) Source {
	return newSource(path, opts, func(s *source, in io.Reader, row func(gotal.Tick) bool) error {
		d := json.NewDecoder(in)
		if t, err := d.Token(); err != nil || t != json.Delim('[') {
			return errors.Join(errors.New("it isn't a list of objects"), err)
		}
		if stopped, err := readObjects(s, d, row); stopped || err != nil {
			return err
		}
		if _, err := d.Token(); errors.Is(err, io.EOF) { // the end of the list
			return io.ErrUnexpectedEOF
		} else if err != nil {
			return err
		}
		return atEnd(d)
	})
}

// JSONL reads a file with one object on each line, see JSON.
func JSONL(path string, opts ...Option) Source {
	return newSource(path, opts, func(s *source, in io.Reader, row func(gotal.Tick) bool) error {
		d := json.NewDecoder(in)
		if stopped, err := readObjects(s, d, row); stopped || err != nil {
			return err
		}
		return atEnd(d)
	})
}

// atEnd is an error when there is more in the file.
func atEnd(d *json.Decoder) error {
	switch _, err := d.Token(); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return err
	}
	return errors.New("there is more after the last object")
}

func readObjects(s *source, d *json.Decoder, row func(gotal.Tick) bool) (stopped bool, err error) {
	d.UseNumber()
	for n := 1; d.More(); n++ {
		var object map[string]any
		if err := d.Decode(&object); err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return false, fmt.Errorf("object %d: %w", n, err)
		}
		t, err := s.object(object)
		if err != nil {
			return false, fmt.Errorf("object %d: %w", n, err)
		}
		if !row(t) {
			return true, nil
		}
	}
	return false, nil
}

func (s *source) object(object map[string]any) (gotal.Tick, error) {
	fields := map[string]float64{}
	when := ""
	for name, v := range object {
		var text string
		switch v := v.(type) {
		case json.Number:
			text = v.String()
		case string:
			text = v
		default:
			continue
		}
		if strings.EqualFold(name, s.timeColumn) {
			when = text
		} else if f, ok := number(text); ok {
			fields[strings.ToLower(name)] = f
		}
	}
	if when == "" {
		return nil, fmt.Errorf("it has no %q", s.timeColumn)
	}
	t, err := s.parseTime(when)
	if err != nil {
		return nil, fmt.Errorf("%s is %q, %w", s.timeColumn, when, err)
	}
	return tick.NewTick(t, s.duration, fields, nil, nil), nil
}
