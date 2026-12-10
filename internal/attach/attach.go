// Package attach decides whether an uploaded document may be offered for
// download from the site, and as what. It reads structure, never the file
// name or the type the browser claimed, and refuses anything that carries
// active content: macros, scripts, ActiveX, OLE packages, external templates,
// DDE fields, and the PDF actions that run code or open other files.
//
// It never extracts anything to disk, and every read is capped, so a hostile
// archive costs bounded memory and time.
package attach

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode"
)

// Kind is an accepted document type.
type Kind struct {
	ContentType string
	Ext         string
	Label       string
}

var (
	PDF  = Kind{"application/pdf", "pdf", "PDF"}
	DOCX = Kind{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", "docx", "Word"}
	XLSX = Kind{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "xlsx", "Excel"}
	PPTX = Kind{"application/vnd.openxmlformats-officedocument.presentationml.presentation", "pptx", "PowerPoint"}
	ODT  = Kind{"application/vnd.oasis.opendocument.text", "odt", "OpenDocument text"}
	ODS  = Kind{"application/vnd.oasis.opendocument.spreadsheet", "ods", "OpenDocument spreadsheet"}
	ODP  = Kind{"application/vnd.oasis.opendocument.presentation", "odp", "OpenDocument presentation"}
)

// Kinds lists every accepted type.
var Kinds = []Kind{PDF, DOCX, XLSX, PPTX, ODT, ODS, ODP}

// ByContentType finds the Kind for a stored content type.
func ByContentType(ct string) (Kind, bool) {
	for _, k := range Kinds {
		if k.ContentType == ct {
			return k, true
		}
	}
	return Kind{}, false
}

// Rejection explains, in words the uploader can act on, why a file was refused.
type Rejection struct{ Reason string }

func (r *Rejection) Error() string { return r.Reason }

func reject(format string, a ...any) error { return &Rejection{fmt.Sprintf(format, a...)} }

// Limits. An upload is at most a few tens of MiB, so these only bite on
// archives built to exhaust memory.
const (
	maxEntries      = 10_000
	maxDeclaredSize = 256 << 20 // sum of uncompressed sizes a zip may claim
	maxPartRead     = 64 << 20  // any one part we decompress to inspect
)

// maxInflate is the total PDF stream bytes inflated to check one file. A var
// so tests can lower it instead of compressing hundreds of MiB.
var maxInflate = 256 << 20

// Inspect identifies data as one of the accepted kinds, or returns a
// *Rejection saying why it cannot be offered.
func Inspect(data []byte) (Kind, error) {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return PDF, inspectPDF(data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return inspectZip(data)
	}
	return Kind{}, reject("only PDF, Word, Excel, PowerPoint and OpenDocument files are accepted")
}

// --- zip containers (OOXML and ODF) -----------------------------------------

func inspectZip(data []byte) (Kind, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Kind{}, reject("the file is not a readable document archive")
	}
	if len(zr.File) > maxEntries {
		return Kind{}, reject("the archive has too many parts")
	}
	seen := make(map[string]bool, len(zr.File))
	var declared uint64
	for _, f := range zr.File {
		// Two parts with one name read differently in different apps.
		key := strings.ToLower(f.Name)
		if seen[key] {
			return Kind{}, reject("the archive contains %q twice", f.Name)
		}
		seen[key] = true
		declared += f.UncompressedSize64
		if declared > maxDeclaredSize {
			return Kind{}, reject("the document expands to more than 256 MiB")
		}
	}
	if len(zr.File) > 0 && zr.File[0].Name == "mimetype" {
		return inspectODF(zr)
	}
	if seen["[content_types].xml"] {
		return inspectOOXML(zr)
	}
	return Kind{}, reject("only PDF, Word, Excel, PowerPoint and OpenDocument files are accepted")
}

func readPart(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, reject("part %q cannot be read", f.Name)
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, reject("part %q cannot be read", f.Name)
	}
	if int64(len(b)) > limit {
		return nil, reject("part %q is too large to check", f.Name)
	}
	return b, nil
}

var ooxmlMain = []struct {
	marker string
	kind   Kind
}{
	{"application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml", DOCX},
	{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml", XLSX},
	{"application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml", PPTX},
}

func inspectOOXML(zr *zip.Reader) (Kind, error) {
	var kind Kind
	for _, f := range zr.File {
		if !strings.EqualFold(f.Name, "[Content_Types].xml") {
			continue
		}
		ct, err := readPart(f, 1<<20)
		if err != nil {
			return kind, err
		}
		lower := strings.ToLower(string(ct))
		if strings.Contains(lower, "macroenabled") || strings.Contains(lower, "vbaproject") {
			return kind, reject("macro-enabled documents are not accepted; save it as a plain .docx, .xlsx or .pptx")
		}
		found := 0
		for _, m := range ooxmlMain {
			if strings.Contains(lower, m.marker) {
				kind, found = m.kind, found+1
			}
		}
		if found != 1 {
			return kind, reject("only Word, Excel and PowerPoint documents are accepted (not templates or slide shows)")
		}
	}

	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		base := path.Base(name)
		switch {
		case base == "vbaproject.bin" || base == "vbadata.xml" || base == "vbaprojectsignature.bin":
			return kind, reject("the document contains macros")
		case strings.Contains(name, "/activex/"):
			return kind, reject("the document contains ActiveX controls")
		case strings.Contains(name, "/embeddings/") && path.Ext(base) == ".bin":
			return kind, reject("the document contains an embedded OLE object, which can carry a program")
		case strings.HasPrefix(name, "xl/externallinks/"):
			return kind, reject("the workbook links to other workbooks")
		case strings.HasSuffix(name, ".rels"):
			b, err := readPart(f, 4<<20)
			if err != nil {
				return kind, err
			}
			if t := externalRelationship(b); t != "" {
				return kind, reject("the document loads %s from outside the file", t)
			}
		case kind == DOCX && strings.HasPrefix(name, "word/") && strings.HasSuffix(name, ".xml"):
			b, err := readPart(f, maxPartRead)
			if err != nil {
				return kind, err
			}
			if hasDDE(b) {
				return kind, reject("the document contains a DDE field, which can run commands")
			}
		}
	}
	return kind, nil
}

// externalRelationship returns the type of the first relationship that
// fetches something from outside the package. Hyperlinks are fine: they are
// links a reader chooses to follow. Anything else loads on open (remote
// templates, images, OLE links, frames).
func externalRelationship(rels []byte) string {
	s := string(rels)
	for {
		i := strings.Index(s, "<Relationship ")
		if i < 0 {
			return ""
		}
		s = s[i:]
		end := strings.IndexByte(s, '>')
		if end < 0 {
			return ""
		}
		el := s[:end]
		s = s[end:]
		if !strings.Contains(strings.ToLower(el), `targetmode="external"`) {
			continue
		}
		typ := attr(el, "Type")
		if strings.HasSuffix(typ, "/hyperlink") {
			continue
		}
		if t := path.Base(typ); t != "" && t != "." {
			return "a " + t
		}
		return "content"
	}
}

func attr(el, name string) string {
	_, rest, ok := strings.Cut(el, name+`="`)
	if !ok {
		return ""
	}
	v, _, _ := strings.Cut(rest, `"`)
	return v
}

// hasDDE spots DDE and DDEAUTO field codes, in both simple fields
// (w:instr="DDEAUTO ...") and complex ones (<w:instrText>DDEAUTO ...).
func hasDDE(xml []byte) bool {
	s := strings.ToUpper(string(xml))
	for _, open := range []string{`W:INSTR="`, "<W:INSTRTEXT"} {
		rest := s
		for {
			i := strings.Index(rest, open)
			if i < 0 {
				break
			}
			rest = rest[i+len(open):]
			if open == "<W:INSTRTEXT" {
				gt := strings.IndexByte(rest, '>')
				if gt < 0 {
					break
				}
				rest = rest[gt+1:]
			}
			code := strings.TrimLeft(rest, " \t\r\n\"")
			if strings.HasPrefix(code, "DDE ") || strings.HasPrefix(code, "DDEAUTO") {
				return true
			}
		}
	}
	return false
}

var odfTypes = map[string]Kind{ODT.ContentType: ODT, ODS.ContentType: ODS, ODP.ContentType: ODP}

func inspectODF(zr *zip.Reader) (Kind, error) {
	first := zr.File[0]
	if first.Method != zip.Store {
		return Kind{}, reject("the OpenDocument mimetype entry is compressed, which the format forbids")
	}
	mt, err := readPart(first, 128)
	if err != nil {
		return Kind{}, err
	}
	kind, ok := odfTypes[string(mt)]
	if !ok {
		return kind, reject("only OpenDocument text, spreadsheet and presentation files are accepted")
	}
	var hasContent bool
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		switch {
		case strings.HasPrefix(name, "basic/") || strings.HasPrefix(name, "scripts/") ||
			strings.Contains(name, "/basic/") || strings.Contains(name, "/scripts/"):
			return kind, reject("the document contains macros")
		case name == "content.xml" || name == "styles.xml" || strings.HasSuffix(name, "/content.xml"):
			hasContent = hasContent || name == "content.xml"
			b, err := readPart(f, maxPartRead)
			if err != nil {
				return kind, err
			}
			lower := strings.ToLower(string(b))
			if strings.Contains(lower, "<script:event-listener") ||
				strings.Contains(lower, "vnd.sun.star.script:") ||
				strings.Contains(lower, `href="macro:`) {
				return kind, reject("the document runs macros on events")
			}
		}
	}
	if !hasContent {
		return kind, reject("the document has no content")
	}
	return kind, nil
}

// --- PDF ---------------------------------------------------------------------

// pdfDenied are the name objects for actions that run script, start
// programs, open or submit to other files, or carry other files inside.
var pdfDenied = map[string]string{
	"JavaScript":    "JavaScript",
	"JS":            "JavaScript",
	"Launch":        "an action that starts a program",
	"EmbeddedFile":  "an embedded file",
	"EmbeddedFiles": "an embedded file",
	"RichMedia":     "rich media (Flash or video that runs code)",
	"XFA":           "an XFA form",
	"SubmitForm":    "a form that submits data",
	"ImportData":    "an action that imports data",
	"GoToR":         "a link that opens another file",
	"GoToE":         "a link into an embedded file",
}

func inspectPDF(data []byte) error {
	tail := data[max(0, len(data)-2048):]
	if !bytes.Contains(tail, []byte("%%EOF")) {
		return reject("the PDF is incomplete")
	}
	if what := pdfScan(data); what != "" {
		return reject("the PDF contains %s", what)
	}
	budget := maxInflate
	for rest := data; ; {
		i := bytes.Index(rest, []byte("stream"))
		if i < 0 {
			break
		}
		rest = rest[i+len("stream"):]
		if bytes.HasPrefix(rest, []byte("\r\n")) {
			rest = rest[2:]
		} else if bytes.HasPrefix(rest, []byte("\n")) {
			rest = rest[1:]
		} else {
			continue // "endstream", or the word inside some other token
		}
		end := bytes.Index(rest, []byte("endstream"))
		if end < 0 {
			break
		}
		body := rest[:end]
		rest = rest[end:]
		out, err := inflate(body, budget)
		if errors.Is(err, errBudget) {
			return reject("the PDF expands too far to check")
		}
		if err != nil {
			continue // not Flate: images (DCT), fonts, or raw data
		}
		budget -= len(out)
		if what := pdfScan(out); what != "" {
			return reject("the PDF contains %s", what)
		}
	}
	return nil
}

// pdfScan walks the PDF name objects in b, decoding #xx escapes, so
// /J#61vaScript is caught as /JavaScript. It also refuses encryption, which
// would hide the streams from this check.
func pdfScan(b []byte) string {
	for i := 0; i < len(b); i++ {
		if b[i] != '/' {
			continue
		}
		var name []byte
		j := i + 1
		for ; j < len(b) && !pdfDelim(b[j]); j++ {
			c := b[j]
			if c == '#' && j+2 < len(b) && isHex(b[j+1]) && isHex(b[j+2]) {
				c = unhex(b[j+1])<<4 | unhex(b[j+2])
				j += 2
			}
			name = append(name, c)
		}
		i = j - 1
		if what, bad := pdfDenied[string(name)]; bad {
			return what
		}
		if string(name) == "Encrypt" {
			return "encryption, so it cannot be checked"
		}
	}
	return ""
}

func pdfDelim(c byte) bool {
	return unicode.IsSpace(rune(c)) || c == 0 || strings.IndexByte("()<>[]{}/%", c) >= 0
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c|0x20 >= 'a' && c|0x20 <= 'f')
}

func unhex(c byte) byte {
	if c <= '9' {
		return c - '0'
	}
	return c | 0x20 - 'a' + 10
}
