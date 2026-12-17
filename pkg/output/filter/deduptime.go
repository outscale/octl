/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package filter

import (
	"context"
	"crypto/sha1" //nolint: gosec
	"encoding/json/v2"
	"iter"
	"slices"
	"time"

	"github.com/outscale/octl/pkg/output/result"
)

type DedupByTime struct {
	current [][shaSize]byte
	maxDate time.Time
}

func (j *DedupByTime) Filter(ctx context.Context, seq iter.Seq[result.Result]) iter.Seq[result.Result] {
	return func(yield func(result.Result) bool) {
		for v := range seq {
			if v.Error != nil {
				_ = yield(v)
				return
			}

			var t time.Time
			var err error

			// Filter by time expects that the first col is an increasing time
			if ss, ok := v.Ok.([]string); ok {
				t, err = time.Parse(time.RFC3339, ss[0])
			}
			switch {
			case t.IsZero() || err != nil:
			case t.Before(j.maxDate):
				continue
			case t.Equal(j.maxDate):
			default:
				j.maxDate = t
				j.current = j.current[:0]
			}

			js, err := json.Marshal(v.Ok, json.Deterministic(true))
			if err == nil {
				hash := sha1.Sum(js) //nolint: gosec
				if slices.ContainsFunc(j.current, func(e [shaSize]byte) bool {
					return hash == e
				}) {
					continue
				}
				j.current = append(j.current, hash)
			}
			if !yield(v) {
				return
			}
		}
	}
}

func NewDedupByTime() *DedupByTime {
	return &DedupByTime{
		current: make([][shaSize]byte, dedupBuffer),
	}
}

var _ Interface = (*DedupByTime)(nil)
