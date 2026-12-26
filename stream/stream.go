// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package stream runs indicators on live ticks.
package stream

import (
	"fmt"
	"sync"
	"time"

	"github.com/rangertaha/gotal"
)

// Stream implements gotal.Stream. Read Ticks until it is closed, then Err.
type Stream struct {
	name  string
	ticks chan gotal.Tick
	errs  chan error
	done  chan struct{} // closed by Close
	end   chan struct{} // closed when the stream ends
	once  sync.Once
	up    gotal.Stream

	mu  sync.Mutex
	err error
}

// maxErrors is how many errors wait in Errors. More are dropped, so a program
// that doesn't read them isn't stopped by them.
const maxErrors = 16

func start(name string, up gotal.Stream, run func(*Stream)) *Stream {
	s := &Stream{
		name: name, up: up,
		ticks: make(chan gotal.Tick), errs: make(chan error, maxErrors), done: make(chan struct{}), end: make(chan struct{}),
	}
	go func() {
		defer close(s.ticks)
		defer close(s.end)
		defer close(s.errs)
		run(s)
	}()
	return s
}

// Generate returns a stream of the ticks that fn emits. The stream ends when fn
// returns. When emit returns false the stream is closed and fn has to return.
func Generate(name string, fn func(emit func(gotal.Tick) bool) error) *Stream {
	return start(name, nil, func(s *Stream) {
		if err := fn(s.emit); err != nil {
			s.fail(err)
		}
	})
}

// New returns a stream of the ticks and errors in the given channels. It ends
// when ticks is closed. When it ends before that, by Close or an error, nobody
// reads ticks anymore, so the sender needs its own way to stop. Generate has one.
func New(name string, ticks <-chan gotal.Tick, errs ...<-chan error) *Stream {
	return start(name, nil, func(s *Stream) {
		var e <-chan error
		if len(errs) > 0 {
			e = errs[0]
		}
		s.forward(ticks, e, s.emit)
	})
}

func (s *Stream) Name() string             { return s.name }
func (s *Stream) Ticks() <-chan gotal.Tick { return s.ticks }

// Errors has the errors, up to 16 when nobody reads them. It is closed with Ticks.
func (s *Stream) Errors() <-chan error { return s.errs }

// Err returns the first error. Call it after Ticks is closed.
func (s *Stream) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Ready says if the stream is still open.
func (s *Stream) Ready() bool {
	select {
	case <-s.done:
		return false
	case <-s.end:
		return false
	default:
		return true
	}
}

// Close stops the stream and the ones it reads from. It is safe to call more
// than once.
func (s *Stream) Close() {
	s.once.Do(func() {
		close(s.done)
		if s.up != nil {
			s.up.Close()
		}
	})
}

// Print writes the ticks to stdout until the stream ends.
func (s *Stream) Print() {
	fmt.Printf("# stream %s\n", s.name)
	for t := range s.ticks {
		fields, _ := t.Fields()
		signals, _ := t.Signals()
		fmt.Printf("%s fields=%v signals=%v\n", t.Time().UTC().Format(time.RFC3339), fields, signals)
	}
}

func (s *Stream) emit(t gotal.Tick) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case s.ticks <- t:
		return true
	case <-s.done:
		return false
	}
}

func (s *Stream) fail(err error) {
	s.mu.Lock()
	if s.err == nil {
		s.err = err
	}
	s.mu.Unlock()
	select {
	case s.errs <- err:
	default:
	}
}

// forward calls fn for each tick until it returns false or ticks is closed, and
// copies errs.
func (s *Stream) forward(ticks <-chan gotal.Tick, errs <-chan error, fn func(gotal.Tick) bool) {
	for {
		select {
		case t, ok := <-ticks:
			if !ok {
				s.drain(errs)
				return
			}
			if !fn(t) {
				return
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			s.fail(err)
		case <-s.done:
			return
		}
	}
}

// drain copies the errors that are waiting in errs.
func (s *Stream) drain(errs <-chan error) {
	for {
		select {
		case err, ok := <-errs:
			if !ok {
				return
			}
			s.fail(err)
		default:
			return
		}
	}
}

var _ gotal.Stream = (*Stream)(nil)
