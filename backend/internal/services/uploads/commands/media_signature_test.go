package commands

import "testing"

func TestMediaContainerSignatures(t *testing.T) {
	cases := []struct {
		name        string
		header      []byte
		contentType string
		valid       bool
	}{
		{"quicktime", []byte("\x00\x00\x00\x10ftypqt  \x00\x00\x00\x00"), "video/quicktime", true},
		{"heic", []byte("\x00\x00\x00\x10ftypheic\x00\x00\x00\x00"), "image/heic", true},
		{"compatible heic", []byte("\x00\x00\x00\x14ftypmif1\x00\x00\x00\x00heic"), "image/heic", true},
		{"avif", []byte("\x00\x00\x00\x10ftypavif\x00\x00\x00\x00"), "image/heic", false},
		{"truncated", []byte("\x00\x00\x00\x20ftypheic\x00\x00\x00\x00"), "image/heic", false},
		{"mp4 as quicktime", []byte("\x00\x00\x00\x10ftypmp42\x00\x00\x00\x00"), "video/quicktime", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if matchesMediaSignature(tc.header, tc.contentType) != tc.valid {
				t.Fatal("unexpected signature decision")
			}
		})
	}
}
