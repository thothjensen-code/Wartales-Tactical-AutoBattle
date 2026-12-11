package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLifecycle(t *testing.T) {
	o, e := os.ReadFile(os.Getenv("WARTALES_ORIGINAL"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	p := gameFile(dir)
	if e = os.WriteFile(p, o, 0644); e != nil {
		t.Fatal(e)
	}
	for _, s := range []bool{false, true} {
		for _, i := range []bool{false, true} {
			if _, e = install(dir, s, i); e != nil {
				t.Fatal(e)
			}
			b, _ := os.ReadFile(p)
			if digest(b) != data.Variants[key(s, i)].SHA {
				t.Fatal("wrong output")
			}
			if _, e = install(dir, s, i); e != nil {
				t.Fatal(e)
			}
		}
	}
	if _, e = restore(dir); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p)
	if digest(b) != data.SHA {
		t.Fatal("restore mismatch")
	}
	b, _ = os.ReadFile(filepath.Join(dir, backupName))
	if digest(b) != data.SHA {
		t.Fatal("backup mismatch")
	}
	os.WriteFile(p, []byte("foreign mod"), 0644)
	if _, e = install(dir, false, true); e == nil {
		t.Fatal("accepted unknown mod")
	}
	if _, e = restore(dir); e == nil {
		t.Fatal("overwrote unknown mod")
	}
}
func TestLegacy(t *testing.T) {
	o, e := os.ReadFile(os.Getenv("WARTALES_ORIGINAL"))
	if e != nil {
		t.Fatal(e)
	}
	l, e := os.ReadFile(os.Getenv("WARTALES_LEGACY"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	os.WriteFile(gameFile(dir), l, 0644)
	if _, e = install(dir, false, true); e == nil {
		t.Fatal("accepted without original")
	}
	os.WriteFile(filepath.Join(dir, "hlboot.dat.backup"), o, 0644)
	if _, e = install(dir, false, true); e != nil {
		t.Fatal(e)
	}
	if _, e = restore(dir); e != nil {
		t.Fatal(e)
	}
}
