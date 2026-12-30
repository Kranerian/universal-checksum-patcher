package main

import "fmt"

// EU4 native Linux checksum gate, derived from the signature upstream used
// until commit 52da14a. All call displacements are wildcarded.
//
//	call ...; mov ebx,eax; call ...
//	xor esi,esi
//	test ebx,ebx        <- patched to xor ebx,ebx
//	sete sil; mov rdi,rax
const eu4ELFPatchOffset = 14

// -1 matches any byte.
var eu4ELFPattern = []int{
	0xE8, -1, -1, -1, -1, 0x89, 0xC3, 0xE8, -1, -1, -1, -1,
	0x31, 0xF6, 0x85, 0xDB, 0x40, 0x0F, 0x94, 0xC6, 0x48, 0x89, 0xC7,
}

// patchELFEu4 patches data in place. It changes nothing unless there is exactly one match.
func patchELFEu4(data []byte) error {
	var matches []int
	for i := 0; i+len(eu4ELFPattern) <= len(data); i++ {
		if matchesEu4(data[i:]) {
			matches = append(matches, i)
		}
	}

	switch len(matches) {
	case 0:
		return errNoMatch
	case 1:
		data[matches[0]+eu4ELFPatchOffset] = 0x31 // 85 DB -> 31 DB
		return nil
	default:
		return fmt.Errorf("expected 1 EU4 match, found %d; refusing to patch", len(matches))
	}
}

func matchesEu4(window []byte) bool {
	for i, want := range eu4ELFPattern {
		if want >= 0 && window[i] != byte(want) {
			return false
		}
	}
	return true
}
