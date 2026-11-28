package main

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"ntpdir/internal/core"
)

// fakeChrony replaces chronyc, the restart and the two directories for one test.
type fakeChrony struct {
	mu       sync.Mutex
	calls    [][]string
	restarts int
	reloadOK bool
	answers  map[string]string
}

func hookChrony(t *testing.T) *fakeChrony {
	t.Helper()
	f := &fakeChrony{reloadOK: true, answers: map[string]string{}}
	oc, or_, os_, oc2, om, ow := core.Chronyc, core.ChronyRestart, core.ChronySourceDir, core.ChronyConfDir, core.Chrony, core.ChronyServingFn
	core.ChronySourceDir, core.ChronyConfDir = t.TempDir(), t.TempDir()
	core.Chrony = &core.ChronyMgr{Warned: map[string]time.Time{}}
	core.Chronyc = func(args ...string) ([]byte, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, args)
		key := strings.Join(args, " ")
		if key == "reload sources" {
			if !f.reloadOK {
				return nil, errors.New("chronyc: 506 Cannot talk to daemon")
			}
			return []byte("200 OK\n"), nil
		}
		if strings.HasPrefix(key, "deny ") || strings.HasPrefix(key, "allow ") {
			return []byte("200 OK\n"), nil
		}
		if a, ok := f.answers[key]; ok {
			return []byte(a), nil
		}
		return nil, errors.New("chronyc: no such answer: " + key)
	}
	core.ChronyRestart = func() error { f.mu.Lock(); f.restarts++; f.mu.Unlock(); return nil }
	t.Cleanup(func() {
		core.Chronyc, core.ChronyRestart, core.ChronySourceDir, core.ChronyConfDir, core.Chrony, core.ChronyServingFn = oc, or_, os_, oc2, om, ow
	})
	return f
}

func (f *fakeChrony) reloads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if strings.Join(c, " ") == "reload sources" {
			n++
		}
	}
	return n
}
