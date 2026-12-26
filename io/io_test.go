// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package io_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rangertaha/gotal/io"
)

func file(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRead(t *testing.T) {
	for name, text := range map[string]string{
		"btc.csv":   "\ufeffTime,Close, Volume,note\n2026-01-02,2,,NAN\n2026-01-01,1.5,10,a\n",
		"btc.json":  `[{"time":"2026-01-02","close":2,"note":"b"},{"time":"2026-01-01","close":"1.5","volume":10,"x":null}]`,
		"btc.jsonl": "{\"time\":\"2026-01-02\",\"close\":2}\n{\"time\":1767225600000,\"close\":1.5,\"volume\":10}\n",
	} {
		ts, err := io.Read(file(t, name, text))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if ts.Name() != "btc" || !slices.Equal(ts.Column("close"), []float64{1.5, 2}) || ts.Column("volume")[0] != 10 || ts.Column("note") != nil {
			t.Errorf("%s: %s has close %v and volume %v", name, ts.Name(), ts.Column("close"), ts.Column("volume"))
		}
		if want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); !ts.First().Time().Equal(want) {
			t.Errorf("%s starts at %v", name, ts.First().Time())
		}
	}
}

func TestReadErrors(t *testing.T) {
	for name, tt := range map[string][2]string{
		"a.txt":   {"", "can't read"},
		"b.csv":   {"", "header"},
		"c.csv":   {"date,close\n", "no column"},
		"d.csv":   {"time,close\n2026-01-01,1\nsoon,2\n", "line 3"},
		"e.csv":   {"time,close\n2026-01-01\n", "wrong number of fields"},
		"f.csv":   {"time,close\n2026-01-01,\"1\n", "quote"},
		"g.json":  {"{}", "list of objects"},
		"h.json":  {`[{"time":1,"close":1},`, "unexpected EOF"},
		"i.json":  {`[{"time":1,"close":1}`, "unexpected EOF"},
		"j.json":  {`[{"close":1}]`, "object 1"},
		"k.jsonl": {"{\"time\":1}\n{\"time\":\"soon\"}\n", "object 2"},
		"l.jsonl": {"{\"time\":1}\n{\"time\":", "object 2"},
		"m.jsonl": {"{\"time\":1}\n]\n{\"time\":2}\n", "invalid character"},
		"n.json":  {`[{"time":1}] {"time":2}`, "after the last"},
	} {
		_, err := io.Read(file(t, name, tt[0]))
		if err == nil || !strings.Contains(err.Error(), tt[1]) {
			t.Errorf("%s: the error is %v, want %q", name, err, tt[1])
		}
	}
	if _, err := io.Read("missing.csv"); !os.IsNotExist(err) {
		t.Errorf("the error of a missing file is %v", err)
	}
}

func TestTimes(t *testing.T) {
	want := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, raw := range []string{"2000-01-01", "2000-01-01T00:00:00Z", "2000-01-01 00:00:00", "20000101", "946684800", "946684800.0", "946684800000", "946684800000000", "946684800000000000"} {
		ticks, err := io.CSV(file(t, "x.csv", "time,close\n"+raw+",1\n")).Ticks()
		if err != nil || !ticks[0].Time().Equal(want) {
			t.Errorf("%s is %v, %v", raw, ticks, err)
		}
	}
}

func TestOptions(t *testing.T) {
	path := file(t, "x.csv", "day,close\n02.01.2026,1\n")
	if ts, err := io.Read(path, io.TimeColumn("Day"), io.TimeLayouts("02.01.2006")); err != nil || ts.Len() != 1 {
		t.Errorf("Read with options: %v", err)
	}
	ticks, err := io.CSV(path, io.TimeColumn("Day"), io.TimeLayouts("02.01.2006"), io.Duration(24*time.Hour)).Ticks()
	if err != nil {
		t.Fatal(err)
	}
	if got := ticks[0]; !got.Time().Equal(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)) || got.Duration() != 24*time.Hour {
		t.Errorf("the tick is at %v for %v", got.Time(), got.Duration())
	}
}

func TestStream(t *testing.T) {
	const rows = "{\"time\":1,\"close\":1}\n{\"time\":2,\"close\":2}\n"
	s := io.JSONL(file(t, "x.jsonl", rows+"oops")).Stream()
	n := 0
	for range s.Ticks() {
		n++
	}
	if n != 2 || s.Err() == nil {
		t.Errorf("%d ticks, error %v", n, s.Err())
	}
	for _, src := range []io.Source{
		io.JSONL(file(t, "x.jsonl", rows)), io.CSV(file(t, "x.csv", "time,close\n1,1\n2,2\n")), io.JSON(file(t, "x.json", `[{"time":1},{"time":2}]`)),
	} {
		s := src.Stream()
		<-s.Ticks()
		s.Close()
		for range s.Ticks() {
		}
		if s.Err() != nil {
			t.Error(s.Err())
		}
	}
}
