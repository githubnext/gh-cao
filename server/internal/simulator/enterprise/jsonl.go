package enterprise

import (
	"math"
	"slices"
	"strconv"
	"unicode/utf8"
)

// appendEvent writes one session event without reflection. Session documents
// dominate simulator output, and reflection-based encoding is several times
// slower under js/wasm. Output is identical to encoding/json with HTML
// escaping disabled.
func appendEvent(buffer []byte, event sessionEvent) []byte {
	buffer = append(buffer, `{"type":`...)
	buffer = appendString(buffer, event.Type)
	buffer = append(buffer, `,"data":`...)
	buffer = appendJSON(buffer, event.Data)
	if event.Timestamp != "" {
		buffer = append(buffer, `,"timestamp":`...)
		buffer = appendString(buffer, event.Timestamp)
	}
	buffer = append(buffer, `,"provenance":{"phase":`...)
	buffer = appendString(buffer, event.Provenance.Phase)
	buffer = append(buffer, `,"component":`...)
	buffer = appendString(buffer, event.Provenance.Component)
	return append(buffer, "}}"...)
}

func appendJSON(buffer []byte, value any) []byte {
	switch value := value.(type) {
	case nil:
		return append(buffer, "null"...)
	case string:
		return appendString(buffer, value)
	case bool:
		return strconv.AppendBool(buffer, value)
	case int:
		return strconv.AppendInt(buffer, int64(value), 10)
	case float64:
		return appendFloat(buffer, value)
	case []string:
		buffer = append(buffer, '[')
		for index, item := range value {
			if index > 0 {
				buffer = append(buffer, ',')
			}
			buffer = appendString(buffer, item)
		}
		return append(buffer, ']')
	case []any:
		buffer = append(buffer, '[')
		for index, item := range value {
			if index > 0 {
				buffer = append(buffer, ',')
			}
			buffer = appendJSON(buffer, item)
		}
		return append(buffer, ']')
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		buffer = append(buffer, '{')
		for index, key := range keys {
			if index > 0 {
				buffer = append(buffer, ',')
			}
			buffer = appendString(buffer, key)
			buffer = append(buffer, ':')
			buffer = appendJSON(buffer, value[key])
		}
		return append(buffer, '}')
	default:
		return append(buffer, marshal(value)...)
	}
}

// appendFloat follows encoding/json's ES6 number formatting.
func appendFloat(buffer []byte, value float64) []byte {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		panic("synthetic session value is not a finite number")
	}
	format := byte('f')
	if absolute := math.Abs(value); absolute != 0 && (absolute < 1e-6 || absolute >= 1e21) {
		format = 'e'
	}
	start := len(buffer)
	buffer = strconv.AppendFloat(buffer, value, format, -1, 64)
	if format == 'e' {
		// Clean up e-09 to e-9.
		if count := len(buffer) - start; count >= 4 && buffer[len(buffer)-4] == 'e' && buffer[len(buffer)-3] == '-' && buffer[len(buffer)-2] == '0' {
			buffer[len(buffer)-2] = buffer[len(buffer)-1]
			buffer = buffer[:len(buffer)-1]
		}
	}
	return buffer
}

const hexDigits = "0123456789abcdef"

func appendString(buffer []byte, value string) []byte {
	buffer = append(buffer, '"')
	start := 0
	for index := 0; index < len(value); {
		character := value[index]
		if character < utf8.RuneSelf {
			if character >= 0x20 && character != '"' && character != '\\' {
				index++
				continue
			}
			buffer = append(buffer, value[start:index]...)
			switch character {
			case '"', '\\':
				buffer = append(buffer, '\\', character)
			case '\n':
				buffer = append(buffer, '\\', 'n')
			case '\r':
				buffer = append(buffer, '\\', 'r')
			case '\t':
				buffer = append(buffer, '\\', 't')
			case '\b':
				buffer = append(buffer, '\\', 'b')
			case '\f':
				buffer = append(buffer, '\\', 'f')
			default:
				buffer = append(buffer, '\\', 'u', '0', '0', hexDigits[character>>4], hexDigits[character&0xf])
			}
			index++
			start = index
			continue
		}
		decoded, size := utf8.DecodeRuneInString(value[index:])
		if decoded == utf8.RuneError && size == 1 || decoded == '\u2028' || decoded == '\u2029' {
			buffer = append(buffer, value[start:index]...)
			switch decoded {
			case '\u2028':
				buffer = append(buffer, `\u2028`...)
			case '\u2029':
				buffer = append(buffer, `\u2029`...)
			default:
				buffer = append(buffer, `\ufffd`...)
			}
			index += size
			start = index
			continue
		}
		index += size
	}
	buffer = append(buffer, value[start:]...)
	return append(buffer, '"')
}
