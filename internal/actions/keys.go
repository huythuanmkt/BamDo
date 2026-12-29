package actions

import (
	"fmt"
	"strings"
)

// Windows Virtual-Key constants (defined platform-independently so tests run everywhere).
const (
	vkBackspace   uint16 = 0x08
	vkTab         uint16 = 0x09
	vkReturn      uint16 = 0x0D
	vkShift       uint16 = 0x10
	vkControl     uint16 = 0x11
	vkMenu        uint16 = 0x12 // Alt
	vkPause       uint16 = 0x13
	vkEscape      uint16 = 0x1B
	vkSpace       uint16 = 0x20
	vkPrior       uint16 = 0x21 // Page Up
	vkNext        uint16 = 0x22 // Page Down
	vkEnd         uint16 = 0x23
	vkHome        uint16 = 0x24
	vkLeft        uint16 = 0x25
	vkUp          uint16 = 0x26
	vkRight       uint16 = 0x27
	vkDown        uint16 = 0x28
	vkSnapshot    uint16 = 0x2C // PrintScreen
	vkInsert      uint16 = 0x2D
	vkDelete      uint16 = 0x2E
	vkLWin        uint16 = 0x5B
	vkF1          uint16 = 0x70
	vkVolumeMute  uint16 = 0xAD
	vkVolumeDown  uint16 = 0xAE
	vkVolumeUp    uint16 = 0xAF
	vkMediaNext   uint16 = 0xB0
	vkMediaPrev   uint16 = 0xB1
	vkMediaStop   uint16 = 0xB2
	vkMediaPlay   uint16 = 0xB3
	vkOem1        uint16 = 0xBA // ;:
	vkOemPlus     uint16 = 0xBB // =+
	vkOemComma    uint16 = 0xBC // ,<
	vkOemMinus    uint16 = 0xBD // -_
	vkOemPeriod   uint16 = 0xBE // .>
	vkOem2        uint16 = 0xBF // /?
	vkOem3        uint16 = 0xC0 // `~
	vkOem4        uint16 = 0xDB // [{
	vkOem5        uint16 = 0xDC // \|
	vkOem6        uint16 = 0xDD // ]}
	vkOem7        uint16 = 0xDE // '"
)

var namedKeys = map[string]uint16{
	"CTRL":        vkControl,
	"CONTROL":     vkControl,
	"ALT":         vkMenu,
	"OPTION":      vkMenu,
	"SHIFT":       vkShift,
	"WIN":         vkLWin,
	"META":        vkLWin,
	"SUPER":       vkLWin,
	"CMD":         vkLWin,
	"ENTER":       vkReturn,
	"RETURN":      vkReturn,
	"TAB":         vkTab,
	"ESC":         vkEscape,
	"ESCAPE":      vkEscape,
	"SPACE":       vkSpace,
	"BACKSPACE":   vkBackspace,
	"BS":          vkBackspace,
	"DEL":         vkDelete,
	"DELETE":      vkDelete,
	"INS":         vkInsert,
	"INSERT":      vkInsert,
	"HOME":        vkHome,
	"END":         vkEnd,
	"PGUP":        vkPrior,
	"PAGEUP":      vkPrior,
	"PGDN":        vkNext,
	"PAGEDOWN":    vkNext,
	"UP":          vkUp,
	"ARROWUP":     vkUp,
	"DOWN":        vkDown,
	"ARROWDOWN":   vkDown,
	"LEFT":        vkLeft,
	"ARROWLEFT":   vkLeft,
	"RIGHT":       vkRight,
	"ARROWRIGHT":  vkRight,
	"PRINTSCREEN": vkSnapshot,
	"PRTSC":       vkSnapshot,
	"PAUSE":       vkPause,
	"PLAY":        vkMediaPlay,
	"NEXTTRACK":   vkMediaNext,
	"PREVTRACK":   vkMediaPrev,
	"STOPTRACK":   vkMediaStop,
	"VOLUP":       vkVolumeUp,
	"VOLDOWN":     vkVolumeDown,
	"VOLMUTE":     vkVolumeMute,
	";":           vkOem1,
	"=":           vkOemPlus,
	"PLUS":        vkOemPlus,
	",":           vkOemComma,
	"-":           vkOemMinus,
	"MINUS":       vkOemMinus,
	".":           vkOemPeriod,
	"/":           vkOem2,
	"SLASH":       vkOem2,
	"`":           vkOem3,
	"BACKQUOTE":   vkOem3,
	"[":           vkOem4,
	"\\":          vkOem5,
	"]":           vkOem6,
	"'":           vkOem7,
}

func init() {
	// Register F1 through F24 (0x70..0x87)
	for i := 1; i <= 24; i++ {
		namedKeys[fmt.Sprintf("F%d", i)] = vkF1 + uint16(i-1)
	}
}

// ParseCombo parses strings like "Ctrl+Shift+P", "Win+E", "F13", or "Ctrl+`".
func ParseCombo(combo string) ([]uint16, error) {
	combo = strings.TrimSpace(combo)
	if combo == "" {
		return nil, fmt.Errorf("empty key combination")
	}
	parts := splitCombo(combo)
	if len(parts) == 0 || len(parts) > 6 {
		return nil, fmt.Errorf("invalid key combination %q", combo)
	}
	keys := make([]uint16, 0, len(parts))
	seen := make(map[uint16]bool, len(parts))
	for _, raw := range parts {
		token := strings.TrimSpace(raw)
		if token == "" {
			return nil, fmt.Errorf("empty key token in %q", combo)
		}
		vk, ok := lookupKey(token)
		if !ok {
			return nil, fmt.Errorf("unsupported key %q in %q", token, combo)
		}
		if seen[vk] {
			continue
		}
		seen[vk] = true
		keys = append(keys, vk)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no valid keys in %q", combo)
	}
	return keys, nil
}

// splitCombo splits on "+" while still allowing a trailing literal "+" (e.g. "Ctrl++").
func splitCombo(combo string) []string {
	if strings.HasSuffix(combo, "++") {
		prefix := strings.TrimSuffix(combo, "++")
		if prefix == "" {
			return []string{"PLUS"}
		}
		parts := strings.Split(prefix, "+")
		return append(parts, "PLUS")
	}
	if combo == "+" {
		return []string{"PLUS"}
	}
	return strings.Split(combo, "+")
}

func lookupKey(token string) (uint16, bool) {
	upper := strings.ToUpper(token)
	if vk, ok := namedKeys[upper]; ok {
		return vk, true
	}
	if len(upper) == 1 {
		ch := upper[0]
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			return uint16(ch), true
		}
	}
	return 0, false
}

// KeyIsExtended reports whether a Windows virtual key requires KEYEVENTF_EXTENDEDKEY.
func KeyIsExtended(vk uint16) bool {
	switch vk {
	case vkLWin, vkInsert, vkDelete, vkHome, vkEnd, vkPrior, vkNext,
		vkLeft, vkUp, vkRight, vkDown, vkSnapshot,
		vkMediaPlay, vkMediaNext, vkMediaPrev, vkMediaStop,
		vkVolumeUp, vkVolumeDown, vkVolumeMute:
		return true
	}
	return false
}
