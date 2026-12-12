/*
MIT License

Copyright (c) 2026 gounix

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/

package data

import (
	"log/slog"
	"sync"
	"time"
)

type (
	RepoT struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
		PullCount int    `json:"pull_count"`
		StarCount int    `json:"star_count"`
	}
	DockerT struct {
		Count   int     `json:"count"`
		Next    string  `json:"next"`
		Results []RepoT `json:"results"`
	}
)

var (
  mu sync.Mutex
  last DockerT
  timestamp time.Time
)

func Put(value DockerT) {
    mu.Lock()
    defer mu.Unlock()

    slog.Info("data.Put", "entries", value.Count)
    last = value
    timestamp = time.Now()
}

func Get() DockerT {
    mu.Lock()
    defer mu.Unlock()

    slog.Info("data.Get ", "entries", last.Count)
    return last
}

func Alive(interval int) bool {
	now := time.Now()
	diff := now.Sub(timestamp)

	// consider the producer dead after it missed 2 intervals
	ok := diff.Seconds() < float64(2 * interval)
	slog.Info("data.Alive", "age", diff.Seconds(), "OK", ok)
	return ok
}

