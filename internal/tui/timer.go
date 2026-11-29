// Copyright (c) 2026 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"strconv"
	"time"
)

func TimerString(d time.Duration) string {
	var buf [15]byte
	return string(AppendTimer(buf[:0], d))
}

func AppendTimer(b []byte, d time.Duration) []byte {
	ms := d.Milliseconds()
	if ms < 0 {
		ms = -ms
	}

	hths := (ms / 10) % 100 // hundredths of a second
	s := ms / 1000
	sec := s % 60
	m := s / 60
	min := m % 60
	hr := m / 60

	if hr > 0 {
		b = strconv.AppendInt(b, hr, 10)
		b = append(b, ':')
	}
	b = append2(b, min)
	b = append(b, ':')
	b = append2(b, sec)
	b = append(b, '.')
	b = append2(b, hths)

	return b
}

func append2(b []byte, v int64) []byte {
	return append(b, byte('0'+v/10), byte('0'+v%10))
}
