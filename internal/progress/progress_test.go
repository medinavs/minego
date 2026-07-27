package progress

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestJobLifecycle(t *testing.T) {
	var last []Snapshot
	OnUpdate(func(s []Snapshot) { last = s })

	j := Start("sodium.jar")
	j.SetTotal(100)
	if _, err := io.Copy(j, bytes.NewReader(make([]byte, 60))); err != nil {
		t.Fatal(err)
	}
	j.Done()

	if len(last) != 1 {
		t.Fatalf("want 1 tracked job, got %d", len(last))
	}
	if last[0].State != "done" || last[0].Done != 60 || last[0].Total != 100 {
		t.Errorf("bad snapshot: %+v", last[0])
	}

	f := Start("bad.jar")
	f.Fail(errors.New("boom"))
	if last[len(last)-1].State != "error" || last[len(last)-1].Err != "boom" {
		t.Errorf("expected error state, got %+v", last[len(last)-1])
	}
}
