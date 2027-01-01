// Package visitor is nina-visitor-plugin: the office's visitor form (GDPR). Nina, greeting a visitor at reception,
// brings the form up on her screen (visitor_form); the visitor types their name and signs it there with a pen; the
// signed form is kept as a PDF in her Google Drive's folder "Visitors"; then her groups (those the person chose on
// her WhatsApp card) hear one plain line that a visitor arrived. The template is one Google Doc, "Visitor form", in
// her Drive's folder "Nina": the office's to write and replace. Google is her own sign-in (plugin.yaml module:
// signin: [google]), not another plugin's.
package visitor

import (
	"errors"
	"strings"
	"time"
)

// G is the plugin: Nina's facilities, Drive's endpoints, the form's state.
type G struct {
	H                        Host
	DriveAPI, DriveUploadAPI string // Drive's REST ("": Google's; tests: a fake's)
	visitor                  visitor
	photos                   string // its setting: the album a visitor's photo goes to ("Visitors"), by the camera plugin
}

// New is the plugin, its settings read (NINA_PLUGIN_CONFIG: visitor_template, visitor_folder; both optional).
func New(h Host) *G {
	g := &G{H: h, photos: visitorsFolder} // the photos' album and the signed forms' folder: one name, "Visitors"
	if c := h.Env("NINA_PLUGIN_CONFIG"); c != "" && c != "null" {
		d := doc{h, []byte(c)}
		g.visitor.template = strings.TrimSpace(d.s("visitor_template")) // a link, an id or a Doc's name
		g.visitor.folder = strings.TrimSpace(d.s("visitor_folder"))     // a link, an id or a folder's name
		if a := strings.Join(strings.Fields(d.s("photos_album")), " "); a != "" {
			g.photos = a
		}
	}
	return g
}

// Start: nothing to check at start; the template is found when the form is first brought up.
func (g *G) Start() error { return nil }

// Tick: nothing kept running.
func (g *G) Tick(time.Time) {}

// Tool: her tasks' one tool, visitor_form.
func (g *G) Tool(name string, args []byte) (string, error) {
	if name != "visitor_form" {
		return "", errors.New("no tool " + name)
	}
	s, err := g.visitorForm()
	if err != nil {
		g.H.Log(name + ": " + err.Error())
		return "", errors.New(name + ": " + err.Error())
	}
	return s, nil
}
