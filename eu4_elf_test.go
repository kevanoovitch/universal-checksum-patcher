package main

import (
	"bytes"
	"testing"
)

func eu4Fixture() []byte {
	return []byte{
		0x80, 0x7B, 0x02, 0x00, 0x74, 0x0F, 0x90,
		0x80, 0x7B, 0x02, 0x00, 0x0F, 0x85, 0xA2, 0x00, 0x00, 0x00,
	}
}

func TestPatchEu4Func(t *testing.T) {
	code := eu4Fixture()
	want := eu4Fixture()
	copy(want[4:], []byte{0x90, 0x90})
	copy(want[11:], []byte{0x90, 0xE9})
	if err := patchEu4Func(code); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(code, want) {
		t.Fatalf("got % X", code)
	}
	if patchEu4Func(code) == nil {
		t.Fatal("second run should fail")
	}
}

func TestPatchEu4FuncPartialMatch(t *testing.T) {
	code := eu4Fixture()[:7]
	orig := bytes.Clone(code)
	if patchEu4Func(code) == nil || !bytes.Equal(code, orig) {
		t.Fatal("must not patch only one site")
	}
}
