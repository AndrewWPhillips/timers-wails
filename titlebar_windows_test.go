package main

import "testing"

func TestABGRToCSS(t *testing.T) {
	tests := []struct {
		name string
		v    uint64
		want string
	}{
		// The DWM AccentColor of a Windows 10 red/magenta accent: the bytes
		// are alpha, blue, green, red, so it comes out reversed.
		{"red accent", 0xFF5E00EA, "#ea005e"},
		{"alpha is dropped", 0x00FFFFFF, "#ffffff"},
		{"each channel stays two digits", 0xFF030201, "#010203"},
		{"black", 0xFF000000, "#000000"},
		// Registry DWORDs are read as uint64; anything above 32 bits is ignored.
		{"high bits ignored", 0x1_FF5E00EA, "#ea005e"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := abgrToCSS(tc.v); got != tc.want {
				t.Errorf("abgrToCSS(%#x) = %q, want %q", tc.v, got, tc.want)
			}
		})
	}
}
