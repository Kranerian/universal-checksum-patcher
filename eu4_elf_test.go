package main

import (
	"bytes"
	"testing"
)

func eu4Fixture() []byte {
	return []byte{
		0x90, 0xE8, 1, 2, 3, 4, 0x89, 0xC3, 0xE8, 5, 6, 7, 8,
		0x31, 0xF6, 0x85, 0xDB, 0x40, 0x0F, 0x94, 0xC6, 0x48, 0x89, 0xC7, 0x90,
	}
}

func TestPatchELFEu4(t *testing.T) {
	data := eu4Fixture()
	want := eu4Fixture()
	want[15] = 0x31
	if err := patchELFEu4(data); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatalf("got % X", data)
	}
	if patchELFEu4(data) == nil {
		t.Fatal("second run should not match")
	}
}

func TestPatchELFEu4Ambiguous(t *testing.T) {
	data := append(eu4Fixture(), eu4Fixture()...)
	orig := bytes.Clone(data)
	if patchELFEu4(data) == nil || !bytes.Equal(data, orig) {
		t.Fatal("ambiguous match must be refused without changes")
	}
}
