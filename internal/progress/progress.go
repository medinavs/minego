// Package progress tracks in-flight downloads (Java, server jars, mods, modpack
// files) and pushes snapshots to a single listener (the UI). It is a
// package-level singleton so the many download call sites don't each need a
// tracker threaded through their signatures.
//
// ponytail: global tracker + one listener; fine for a single-window UI progress
// feed. If we ever need isolation (tests, multiple UIs), inject a *Tracker.
package progress

import (
	"fmt"
	"io"
	"sync"
	"time"
)

// Snapshot is one download's state, JSON-shaped for the frontend.
type Snapshot struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	State string `json:"state"` // "active" | "done" | "error"
	Err   string `json:"err"`
	Total int64  `json:"total"` // bytes; <=0 means unknown (indeterminate)
	Done  int64  `json:"done"`
}

type Job struct {
	id, label   string
	total, done int64
	state, err  string
}

var (
	mu       sync.Mutex
	jobs     []*Job
	listener func([]Snapshot)
	seq      int
	lastEmit time.Time
)

// OnUpdate registers the (single) snapshot listener.
func OnUpdate(fn func([]Snapshot)) { mu.Lock(); listener = fn; mu.Unlock() }

// Start registers a new active download and returns its handle.
func Start(label string) *Job {
	mu.Lock()
	seq++
	j := &Job{id: fmt.Sprintf("d%d", seq), label: label, state: "active"}
	jobs = append(jobs, j)
	mu.Unlock()
	emit(true)
	return j
}

// SetTotal records the expected byte count (from Content-Length).
func (j *Job) SetTotal(n int64) { mu.Lock(); j.total = n; mu.Unlock(); emit(false) }

// Write implements io.Writer so a job can sit in an io.MultiWriter chain.
func (j *Job) Write(p []byte) (int, error) {
	mu.Lock()
	j.done += int64(len(p))
	mu.Unlock()
	emit(false)
	return len(p), nil
}

// Wrap counts bytes read from r (for streamed extraction like the Java JRE).
func (j *Job) Wrap(r io.Reader) io.Reader { return &jobReader{j: j, r: r} }

type jobReader struct {
	j *Job
	r io.Reader
}

func (jr *jobReader) Read(p []byte) (int, error) {
	n, err := jr.r.Read(p)
	if n > 0 {
		mu.Lock()
		jr.j.done += int64(n)
		mu.Unlock()
		emit(false)
	}
	return n, err
}

func (j *Job) Done()        { finish(j, "done", "") }
func (j *Job) Fail(e error) { finish(j, "error", errText(e)) }

func errText(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}

// finish marks the job terminal, emits, and prunes it after a short grace
// period so the frontend can flash the final state.
func finish(j *Job, state, errMsg string) {
	mu.Lock()
	j.state, j.err = state, errMsg
	if state == "done" && j.total <= 0 {
		j.total = j.done
	}
	id := j.id
	mu.Unlock()
	emit(true)
	time.AfterFunc(3*time.Second, func() { remove(id); emit(true) })
}

func remove(id string) {
	mu.Lock()
	out := jobs[:0]
	for _, j := range jobs {
		if j.id != id {
			out = append(out, j)
		}
	}
	jobs = out
	mu.Unlock()
}

// emit pushes a snapshot to the listener. Byte updates are throttled; state
// changes (force=true) always fire.
func emit(force bool) {
	mu.Lock()
	if listener == nil {
		mu.Unlock()
		return
	}
	if !force && time.Since(lastEmit) < 120*time.Millisecond {
		mu.Unlock()
		return
	}
	lastEmit = time.Now()
	snap := make([]Snapshot, len(jobs))
	for i, j := range jobs {
		snap[i] = Snapshot{ID: j.id, Label: j.label, State: j.state, Err: j.err, Total: j.total, Done: j.done}
	}
	fn := listener
	mu.Unlock()
	fn(snap)
}
