package save

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "save.json")
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Open(1, 1) || d.Open(1, 2) {
		t.Fatal("a new save should open only 1-1")
	}
	d.Unlock(9, 1)
	d.Settings.Music = 2
	d.Current = &Game{World: 9, Stage: 1, Lives: 5}
	if err := d.Write(); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Open(8, 4) || got.Open(9, 2) || got.Settings.Music != 2 || got.Current.Lives != 5 {
		t.Fatalf("lost something: %+v", got)
	}
}

func TestBrokenSaveIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Load(path)
	if err == nil || d.Unlocked != 1 {
		t.Fatalf("want an error and a fresh save, got %v %+v", err, d)
	}
	if _, err := os.Stat(path + ".broken"); err != nil {
		t.Fatal(err)
	}
}

func TestRecords(t *testing.T) {
	d := New()
	now := time.Now()
	for i := 1; i <= 12; i++ {
		d.AddRecord(i, i*100, now)
	}
	if len(d.Endless) != maxRecords || d.Endless[0].Score != 1200 {
		t.Fatalf("bad table: %+v", d.Endless)
	}
	if p := d.AddRecord(1, 50, now); p != 0 {
		t.Fatalf("a poor run got place %d", p)
	}
	if p := d.AddRecord(1, 5000, now); p != 1 {
		t.Fatalf("the best run got place %d", p)
	}
}
