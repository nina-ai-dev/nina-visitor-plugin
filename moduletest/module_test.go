// The module in Nina's own module host (nina-live wasmplug), as she loads it: its settings in its environment, her
// Google sign-in by the token facility, Drive answered by a fake here (invented ids, an invented visitor), what it
// tells her kept. NINA_TEST_WASM: a module built already (CI's TinyGo one).
package moduletest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nina-ai-dev/nina-live/wasmplug"
)

var wasm []byte

func TestMain(m *testing.M) {
	if f := os.Getenv("NINA_TEST_WASM"); f != "" {
		var err error
		if wasm, err = os.ReadFile(f); err != nil {
			panic(err)
		}
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "nvp-wasm")
	if err != nil {
		panic(err)
	}
	out := filepath.Join(dir, "nina-visitor.wasm")
	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", out, "../cmd/nina-visitor")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic("building the module: " + err.Error())
	}
	if wasm, err = os.ReadFile(out); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

const template = `<html><body><p>Visitor notice</p><p>Name: {{visitor_name}}</p><p>Date: {{visit_date}}</p><p>{{visitor_signature}}</p></body></html>`

// drive: Google Drive's REST as the form uses it, by method and path; every call kept.
type drive struct{ seen []string }

func (d *drive) RoundTrip(r *http.Request) (*http.Response, error) {
	path := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/upload"), "/drive/v3")
	if strings.HasPrefix(r.URL.Path, "/upload") {
		path = "/upload" + path
	}
	step := r.Method + " " + path
	d.seen = append(d.seen, step)
	code, body := 200, ""
	switch {
	case r.URL.Host != "www.googleapis.com" || r.Header.Get("Authorization") != "Bearer at-1":
		code = 401
	case step == "GET /files" && strings.Contains(r.URL.Query().Get("q"), "name = 'Nina'"):
		body = `{"files":[{"id":"NINA"}]}`
	case step == "GET /files" && strings.Contains(r.URL.Query().Get("q"), "name = 'Visitor form'"):
		body = `{"files":[{"id":"TPL0123456"}]}`
	case step == "GET /files":
		body = `{"files":[{"id":"VIS"}]}`
	case step == "GET /files/TPL0123456/export":
		body = template
	case step == "POST /upload/files" && r.URL.Query().Get("uploadType") == "multipart":
		body = `{"id":"DOC1"}`
	case step == "GET /files/DOC1/export":
		body = "%PDF-1.4 fake"
	case step == "POST /upload/files":
		body = `{"id":"PDF1","parents":["ROOT"]}`
	case step == "PATCH /files/PDF1":
		body = `{"id":"PDF1"}`
	case step == "DELETE /files/DOC1":
		code = 204
	default:
		code = 404
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}, Request: r}, nil
}

func TestTheFormInHerHost(t *testing.T) {
	d := &drive{}
	var told []string
	var log bytes.Buffer
	p, err := wasmplug.Load(context.Background(), wasm, wasmplug.Config{Name: "visitor-form", Data: t.TempDir(), Out: d, Log: &log, Tick: -1,
		Env:     map[string]string{"NINA_PLUGIN_CONFIG": `{}`},
		SignIns: []string{"google"},
		Token:   func(_ context.Context, name string, _ bool) (string, error) { return "at-1", nil },
		Tell:    func(action string, arg []byte) error { told = append(told, action+" "+string(arg)); return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close(context.Background())
	if s, err := p.Tool(context.Background(), []byte("visitor_form"), []byte(`{}`)); err != nil || !strings.Contains(string(s), "on her screen") {
		t.Fatalf("visitor_form: %s %v (log %s)", s, err, &log)
	}
	code, b, err := p.UI(context.Background(), []byte("POST"), []byte("/ui/visitor"), nil)
	var m map[string]any
	json.Unmarshal(b, &m)
	if fs, _ := json.Marshal(m["fields"]); err != nil || code != 200 || string(fs) != `[{"name":"visitor_name"}]` {
		t.Fatalf("its card: %d %s %v", code, b, err)
	}
	// her panel answers a card with her own state: the card reads the plugin's answer from her stream
	if e := told[len(told)-1]; !strings.HasPrefix(e, `plugin_event {"kind":"visitor_state","data":{"on":true,"fields":[{"name":"visitor_name"}]`) {
		t.Fatalf("its card not told: %.200q", e)
	}
	pen := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC"
	code, b, err = p.UI(context.Background(), []byte("POST"), []byte("/ui/visitor/sign"), []byte(`{"fields": {"visitor_name": "Ada Example"}, "signature": "`+pen+`"}`))
	if err != nil || code != 200 || !strings.Contains(string(b), `"done":true`) {
		t.Fatalf("signed: %d %s %v (log %s)", code, b, err, &log)
	}
	if !strings.Contains(strings.Join(d.seen, ","), "PATCH /files/PDF1,DELETE /files/DOC1") {
		t.Errorf("Drive's calls: %v", d.seen)
	}
	if e := told[len(told)-1]; e != `plugin_event {"kind":"visitor_signed","data":{"done":true}}` {
		t.Errorf("its card not told it is signed: %q", e)
	}
	all := strings.Join(told, "\n")
	if !strings.Contains(all, "plugin_task ") || !strings.Contains(all, "Please be polite.") {
		t.Errorf("her groups not asked to be told: %q", told)
	}
	if !strings.Contains(all, `observe {"key":"visitor.photo"`) || !strings.Contains(all, `the album \"visitors\"`) { // where a visitor's photo goes
		t.Errorf("the photos' album not told: %q", told)
	}
	if strings.Contains(log.String(), "Ada Example") || strings.Contains(strings.Join(told, "\n"), "Ada Example") { // CONTROL: no visitor in her logs
		t.Errorf("the visitor in her log: %s %q", &log, told)
	}
}
