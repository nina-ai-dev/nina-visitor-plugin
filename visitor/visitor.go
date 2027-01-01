package visitor

// The visitor form: the office's Google Doc template, its {{placeholders}}
// filled on her card at reception, signed there with a pen, and kept as a PDF in the office's own Drive. Her part is
// one tool, visitor_form, which brings the card up; the signature is the visitor's act on the card, never a
// tool's. Nothing of a visitor is kept here: the fields wait in memory only until the card signs or clears them, and
// no field's value is ever in her log, a health line or an error (the CONTROL: TestTheVisitorIsNeverInHerLog).

import (
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	maxFields    = 20        // placeholders a template may have
	maxValue     = 200       // bytes of one field's value
	maxSignature = 192 << 10 // the pen's PNG as a data URL (the module's in-buffer is 256 KB)
	pngData      = "data:image/png;base64,"
)

// visitor: the form's settings. Nothing of a visitor: the card's answers go through her event log (toCard), so the
// visitor types their name on the screen, never one she was told.
type visitor struct {
	template, folder string // the settings' Doc and folder: a link, an id or a name ("": "Visitor form", "Visitors")
	asked            int    // her quiet tasks asked (their ids)
}

// templateID: a Google Doc's (or folder's) id from its link (…/d/ID/…, …/folders/ID) or the id itself; "" when it is
// neither. An id alone is told from a name by its length (Drive's ids are 28 to 44 letters): "Visitor_form_copy" is a
// name.
func templateID(s string) string {
	s = strings.TrimSpace(s)
	link := false
	for _, mark := range []string{"/d/", "/folders/"} {
		if _, rest, ok := strings.Cut(s, mark); ok {
			s, _, _ = strings.Cut(rest, "/")
			s, _, _ = strings.Cut(s, "?")
			link = true
		}
	}
	if len(s) < 10 || len(s) > 128 || !link && len(s) < minID {
		return ""
	}
	for k := 0; k < len(s); k++ {
		c := s[k]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_') {
			return ""
		}
	}
	return s
}

// minID: the shortest id alone taken as an id (not a name)
const minID = 25

// driveName: a setting that is a name in her Drive (a Doc's, a folder's), not a link or an id: "" when it is one of
// those, or empty.
func driveName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || templateID(s) != "" || strings.Contains(s, "://") {
		return ""
	}
	return s
}

// role: what a placeholder is when it is not a field: "date", "time" or "signature", by its name or its last word
// ({{visit_date}}, {{visitor_signature}}: the office's template of 2026-12-26); "" a field the visitor fills in.
func role(name string) string {
	for _, r := range []string{"date", "time", "signature"} {
		if name == r || strings.HasSuffix(name, "_"+r) {
			return r
		}
	}
	return ""
}

// hers: the placeholders she fills herself, not fields of the card.
func hers(name string) bool { return role(name) != "" }

// placeholder: the name inside {{ }} as the card asks for it ("" when it is not one: Google split it with formatting).
func placeholder(in string) string {
	n := strings.ToLower(strings.TrimSpace(in))
	if n == "" || len(n) > 40 {
		return ""
	}
	for k := 0; k < len(n); k++ {
		c := n[k]
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-' || c == ' ') {
			return ""
		}
	}
	return strings.ReplaceAll(n, " ", "_")
}

// Placeholders: the card's fields, each {{name}} of the template once, in order (date, time and signature are hers).
// A {{…}} that is not a name is said: its words were split by the template's formatting (one word bold, say), and the
// office retypes it in one style.
func Placeholders(html string) ([]string, error) {
	var names []string
	seen := map[string]bool{}
	for rest := html; ; {
		a := strings.Index(rest, "{{")
		if a < 0 {
			break
		}
		b := strings.Index(rest[a+2:], "}}")
		if b < 0 {
			return nil, errors.New("the template has a {{ with no }}")
		}
		raw := rest[a+2 : a+2+b]
		n := placeholder(raw)
		if n == "" {
			return nil, errors.New("the template's {{" + clip(stripTags(raw), 40) + "}} is not one name: retype it in one style, as {{name}}")
		}
		if !hers(n) && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
		rest = rest[a+2+b+2:]
	}
	if len(names) > maxFields {
		return nil, errors.New("the template has more than 20 fields")
	}
	return names, nil
}

func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// htmlText: a value as HTML text (and safe in an attribute).
func htmlText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			if r >= 0x20 || r == '\t' {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// validSignature: the pen's drawing as the card sends it, a PNG data URL (canvas.toDataURL), and nothing else.
func validSignature(s string) error {
	if !strings.HasPrefix(s, pngData+"iVBORw0KGgo") { // a PNG's first bytes in base64
		return errors.New("the signature is not a drawing (a PNG)")
	}
	if len(s) > maxSignature {
		return errors.New("the signature's drawing is too large")
	}
	for k := len(pngData); k < len(s); k++ {
		c := s[k]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '+' || c == '/' || c == '=') {
			return errors.New("the signature is not a drawing (a PNG)")
		}
	}
	return nil
}

// FillForm: the template's HTML with each {{name}} replaced by its field (as text), {{date}} and {{time}} by the
// signing's, and {{signature}} by the pen's drawing and the time; with no {{signature}}, the drawing goes at its end.
// A missing field is said by its name; a field's value never is.
func FillForm(html string, fields map[string]string, signature string, at time.Time) (string, error) {
	names, err := Placeholders(html)
	if err != nil {
		return "", err
	}
	for _, n := range names {
		v := strings.TrimSpace(fields[n])
		if v == "" {
			return "", errors.New("the field " + n + " is empty")
		}
		if len(v) > maxValue {
			return "", errors.New("the field " + n + " is longer than 200 characters")
		}
	}
	if err := validSignature(signature); err != nil {
		return "", err
	}
	when := at.Format("2006-01-02 15:04")
	pen := `<img src="` + signature + `" alt="signature" width="240" height="80"><br>` + when
	var b strings.Builder
	placed := false
	for rest := html; ; {
		a := strings.Index(rest, "{{")
		if a < 0 {
			b.WriteString(rest)
			break
		}
		e := a + 2 + strings.Index(rest[a+2:], "}}") // Placeholders checked each closes
		b.WriteString(rest[:a])
		n := placeholder(rest[a+2 : e])
		switch role(n) {
		case "date":
			b.WriteString(at.Format("2006-01-02"))
		case "time":
			b.WriteString(at.Format("15:04"))
		case "signature":
			if !placed {
				b.WriteString(pen)
				placed = true
			}
		default:
			b.WriteString(htmlText(strings.TrimSpace(fields[n])))
		}
		rest = rest[e+2:]
	}
	out := b.String()
	if !placed {
		p := pen
		if k := strings.LastIndex(strings.ToLower(out), "</body>"); k >= 0 {
			out = out[:k] + "<p>" + p + "</p>" + out[k:]
		} else {
			out += "<p>" + p + "</p>"
		}
	}
	return out, nil
}

// visitorName: the signed PDF's name in the office's folder, as a back office files it (the user, 2026-12-31):
// visitor_form_<the visitor's name>_<the date>, e.g. visitor_form_Ada_Example_2026-12-16. The name is the one the
// visitor typed (the first field named visitor_name, name, full_name, or with "name" in it), in letters and digits
// joined by "_"; none: "visitor". The file stays in her Drive; her log and her groups never get the name.
func visitorName(fields map[string]string, at time.Time) string {
	who := ""
	for _, k := range []string{"visitor_name", "name", "full_name"} {
		if v := strings.TrimSpace(fields[k]); v != "" {
			who = v
			break
		}
	}
	if who == "" {
		keys := make([]string, 0, len(fields))
		for k := range fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if v := strings.TrimSpace(fields[k]); v != "" && strings.Contains(strings.ToLower(k), "name") {
				who = v
				break
			}
		}
	}
	return "visitor_form_" + fileWord(who) + "_" + at.Format("2006-01-02")
}

// fileWord: a name as one word of a file name: its letters and digits (any script), each run of anything else one "_".
func fileWord(s string) string {
	var b strings.Builder
	gap := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if gap && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
			gap = false
		} else {
			gap = true
		}
	}
	if b.Len() == 0 {
		return "visitor"
	}
	return b.String()
}

// visitorForm: the tool. Her screen brings the card up (web/cards.json's tools); the visitor fills it in there.
func (g *G) visitorForm() (string, error) {
	if _, err := g.visitorTemplateID(); err != nil {
		return "", err
	}
	g.H.Tell("plugin_event", obj("kind", "visitor_form", "data=", "{}")) // an open card reads it again
	return "the visitor form is on her screen: the visitor fills it in and signs it there", nil
}

// UI: its card's calls (nina_ui; her panel sends each as a POST, and its answer reaches the card as an event: toCard):
// /ui/visitor (its fields' names and the template; GET too), /ui/visitor/sign ({fields: {name: value}, signature: a
// PNG data URL}), /ui/visitor/clear (the next visitor).
func (g *G) UI(method, path string, body []byte) (int, []byte) {
	switch {
	case (method == "GET" || method == "POST") && path == "/ui/visitor": // her panel's plugin_call is a POST
		return g.toCard("visitor_state", g.visitorState)
	case method == "POST" && path == "/ui/visitor/sign":
		return g.toCard("visitor_signed", func() (int, []byte) { return g.visitorSign(body) })
	case method == "POST" && path == "/ui/visitor/clear":
		return 200, []byte(`{"cleared":true}`)
	case method == "POST" && path == "/nina/answer":
		return g.answered(body)
	}
	return 404, obj("error", "no such card call: "+method+" "+path)
}

// toCard answers a card's call and tells the same answer to her screens as a plugin event of kind: her panel's
// plugin_call answers a card with her own state, never the plugin's body, so the card reads its answer from her
// stream ({"ev": "plugin", "plugin": "visitor-form", "event": kind, ...the answer}).
func (g *G) toCard(kind string, answer func() (int, []byte)) (int, []byte) {
	code, b := answer()
	if err := g.H.Tell("plugin_event", obj("kind", kind, "data=", string(b))); err != nil {
		g.H.Log("visitor form: its card not told: " + err.Error())
	}
	return code, b
}

func (g *G) visitorTemplate() (string, []string, error) {
	id, err := g.visitorTemplateID()
	if err != nil {
		return "", nil, err
	}
	html, err := g.exportTemplate(id)
	if err != nil {
		return "", nil, err
	}
	names, err := Placeholders(html)
	return html, names, err
}

func (g *G) visitorState() (int, []byte) {
	html, names, err := g.visitorTemplate()
	if err != nil {
		g.H.Log("visitor form: " + err.Error())
		return 200, obj("error", err.Error())
	}
	b := []byte(`{"on":true,"fields":[`)
	for k, n := range names {
		if k > 0 {
			b = append(b, ',')
		}
		b = append(b, obj("name", n)...)
	}
	b = append(b, `],"html":`...)
	return 200, append(q(b, html), '}')
}

func (g *G) visitorSign(body []byte) (int, []byte) {
	html, names, err := g.visitorTemplate()
	if err != nil {
		g.H.Log("visitor form: " + err.Error())
		return 200, obj("error", err.Error())
	}
	d := doc{g.H, body}
	fields := make(map[string]string, len(names))
	for _, n := range names {
		fields[n] = d.s("fields." + n)
	}
	at, _ := g.clock()
	filled, err := FillForm(html, fields, d.s("signature"), at)
	if err != nil {
		g.H.Log("visitor form: " + err.Error()) // its words name a field, never its value
		return 200, obj("error", err.Error())
	}
	if err := g.keepSigned(filled, visitorName(fields, at)); err != nil {
		g.H.Log("visitor form: not kept: " + err.Error())
		return 200, obj("error", "not kept: "+err.Error())
	}
	g.H.Log("visitor form: a signed form kept in her Drive")
	g.tellStaff()
	g.photoAlbum(at)
	return 200, []byte(`{"done":true}`)
}

// photoAlbum: where a visitor's photo goes, told to her world once a form is signed (the user, 2027-01-01: the visitor
// form depends on the camera plugin and has its own setting for where photos go; no coupling beyond that). The camera
// plugin takes it (camera_photo, the album named), when she has it and the visitor says yes; this plugin calls no
// other. The line names no visitor: their name is in her talk with them, never in her world from here.
func (g *G) photoAlbum(at time.Time) {
	line := "A visitor signed the visitor form. If you take their photo (camera_photo, only with their yes), it goes to the album \"" +
		g.photos + "\", named as their form: visitor_form_<their name>_" + at.Format("2006-01-02")
	if err := g.H.Tell("observe", obj("key", "visitor.photo", "line", line)); err != nil {
		g.H.Log("visitor form: its photo album not told: " + err.Error())
	}
}
