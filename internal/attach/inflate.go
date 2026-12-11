package attach

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"unicode"
)

var errBudget = errors.New("inflate budget exhausted")

// inflate decompresses a Flate (zlib) stream, refusing to produce more than
// budget bytes. Streams that are not zlib return an error straight away.
func inflate(b []byte, budget int) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, int64(budget)+1))
	if len(out) > budget {
		return nil, errBudget
	}
	// A truncated or padded stream still yields what it decoded; scan that.
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return out, nil
}

// CleanName turns a client-supplied file name into one safe to put in a
// Content-Disposition header: the base name only, letters, digits and a few
// separators, at most 100 characters, with the extension for the detected
// kind (never the one the client sent).
func CleanName(name string, k Kind) string {
	name = name[max(0, lastSep(name)+1):]
	if dot := lastDot(name); dot > 0 {
		name = name[:dot]
	}
	var b []rune
	space := false
	for _, r := range name {
		ok := r == '-' || r == '_' || r == '.' || r == '(' || r == ')' ||
			(r < 0x80 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')) ||
			(r >= 0x80 && isLetterOrDigit(r))
		switch {
		case ok:
			b, space = append(b, r), false
		case !space && len(b) > 0:
			b, space = append(b, ' '), true
		}
		if len(b) >= 100 {
			break
		}
	}
	clean := string(bytes.Trim([]byte(string(b)), " ."))
	if clean == "" {
		clean = "attachment"
	}
	return clean + "." + k.Ext
}

func lastSep(s string) int {
	i := -1
	for j := 0; j < len(s); j++ {
		if s[j] == '/' || s[j] == '\\' {
			i = j
		}
	}
	return i
}

func lastDot(s string) int {
	for j := len(s) - 1; j >= 0; j-- {
		if s[j] == '.' {
			return j
		}
	}
	return -1
}

// isLetterOrDigit keeps accented and non-Latin names readable. Format and
// control characters (such as U+202E, which flips "fdp.exe" to read as
// ".pdf") are neither, so they are dropped.
func isLetterOrDigit(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
