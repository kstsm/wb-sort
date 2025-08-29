package reader

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReadAllLines_LongLinesAndEOF(t *testing.T) {
	long := bytes.Repeat([]byte("a"), 10*1024)
	data := append(append(long, '\n'), []byte("tail")...)

	got, err := readAllLines(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("readAllLines error: %v", err)
	}
	if len(got) != 2 || len(got[0]) != len(long) || got[1] != "tail" {
		t.Fatalf("unexpected lines: %v", got)
	}
}

func TestReadInput_FromFilesAndSTDIN(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "f1.txt")
	f2 := filepath.Join(dir, "f2.txt")
	if err := os.WriteFile(f1, []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("b\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	lines, err := ReadInput([]string{f1, f2})
	if err != nil {
		t.Fatalf("ReadInput files error: %v", err)
	}
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("unexpected file lines: %v", lines)
	}

	old := os.Stdin
	os.Stdin = os.NewFile(uintptr(0), "/dev/stdin")
	pr, pw, _ := os.Pipe()
	_, _ = pw.Write([]byte("x\ny\n"))
	_ = pw.Close()
	os.Stdin = pr
	t.Cleanup(func() { os.Stdin = old })

	lines, err = ReadInput(nil)
	if err != nil {
		t.Fatalf("ReadInput stdin error: %v", err)
	}
	if len(lines) != 2 || lines[0] != "x" || lines[1] != "y" {
		t.Fatalf("unexpected stdin lines: %v", lines)
	}
}
