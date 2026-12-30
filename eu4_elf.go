package main

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"strings"
)

// The native Linux EU4 binary ships with symbols, so the achievement gate is
// located by name (the bool overload that takes SAchievementsCheck).
const eu4Symbol = "_ZNK20CAchievementsManager16IsAchievementsOkERK"

// patchELFEu4 makes IsAchievementsOk ignore the "modified game" flag
// (byte 2 of CAchievementsManager). data is patched in place.
func patchELFEu4(data []byte) error {
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to parse ELF: %w", err)
	}

	symbols, _ := f.Symbols()
	dynamic, _ := f.DynamicSymbols()
	for _, s := range append(symbols, dynamic...) {
		if !strings.HasPrefix(s.Name, eu4Symbol) || elf.ST_TYPE(s.Info) != elf.STT_FUNC {
			continue
		}
		for _, p := range f.Progs {
			if p.Type != elf.PT_LOAD || s.Value < p.Vaddr || s.Value-p.Vaddr+s.Size > p.Filesz {
				continue
			}
			start := p.Off + s.Value - p.Vaddr
			if start+s.Size > uint64(len(data)) {
				return errors.New("function lies outside the file")
			}
			return patchEu4Func(data[start : start+s.Size])
		}
		return errors.New("function is not in a loadable segment")
	}

	return errors.New("IsAchievementsOk symbol not found")
}

// patchEu4Func patches the two tests of the flag, or nothing at all.
//
//	cmpb $0x0,0x2(reg); je  -> je becomes nop nop      (decision)
//	cmpb $0x0,0x2(reg); jne -> jne becomes nop; jmp    (tooltip)
func patchEu4Func(code []byte) error {
	var decision, tooltip []int
	for i := 0; i+6 <= len(code); i++ {
		// 80 /7 with an 8-bit displacement of 2 and immediate 0
		if code[i] != 0x80 || code[i+1]&0xF8 != 0x78 || code[i+1] == 0x7C ||
			code[i+2] != 0x02 || code[i+3] != 0x00 {
			continue
		}
		switch {
		case code[i+4] == 0x74:
			decision = append(decision, i+4)
		case code[i+4] == 0x0F && code[i+5] == 0x85:
			tooltip = append(tooltip, i+4)
		}
	}

	if len(decision) != 1 || len(tooltip) != 1 {
		return fmt.Errorf("unexpected EU4 code (%d decision, %d tooltip matches): already patched or game changed",
			len(decision), len(tooltip))
	}

	copy(code[decision[0]:], []byte{0x90, 0x90})
	copy(code[tooltip[0]:], []byte{0x90, 0xE9}) // rel32 and target stay the same
	return nil
}
