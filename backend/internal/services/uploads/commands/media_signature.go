package commands

import (
	"encoding/binary"
	"net/http"
)

func matchesMediaSignature(header []byte, contentType string) bool {
	switch contentType {
	case "video/quicktime":
		return containerHasBrand(header, "qt  ", nil)
	case "image/heic":
		return containerHasBrand(header, "", map[string]bool{
			"heic": true, "heix": true,
		})
	default:
		return http.DetectContentType(header) == contentType
	}
}

func containerHasBrand(header []byte, required string, allowed map[string]bool) bool {
	if len(header) < 16 || string(header[4:8]) != "ftyp" {
		return false
	}
	size := int(binary.BigEndian.Uint32(header[:4]))
	if size < 16 || size > len(header) || size%4 != 0 {
		return false
	}
	major := string(header[8:12])
	if required != "" {
		return major == required
	}
	if allowed[major] {
		return true
	}
	if major != "mif1" {
		return false
	}
	for offset := 16; offset+4 <= size; offset += 4 {
		if allowed[string(header[offset:offset+4])] {
			return true
		}
	}
	return false
}
