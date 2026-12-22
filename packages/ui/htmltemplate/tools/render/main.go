// Renders the shared parity states (../react/tests/states.json) to <out>/<name>.html.
package main

import (
	"encoding/json"
	"html/template"
	"os"
	"path/filepath"

	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
)

func dec[T any](raw json.RawMessage) T {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		panic(err)
	}
	return v
}

func main() {
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var states []struct {
		Name   string
		Widget string
		Props  json.RawMessage
	}
	if err := json.Unmarshal(b, &states); err != nil {
		panic(err)
	}
	out := os.Args[2]
	if err := os.MkdirAll(out, 0o755); err != nil {
		panic(err)
	}
	for _, s := range states {
		var h template.HTML
		var rerr error
		switch s.Widget {
		case "AuthflySignIn":
			h, rerr = af.AuthflySignIn(dec[af.AuthflySignInProps](s.Props))
		case "AuthflySignUp":
			h, rerr = af.AuthflySignUp(dec[af.AuthflySignUpProps](s.Props))
		case "AuthflyRequest":
			h, rerr = af.AuthflyRequest(dec[af.AuthflyRequestProps](s.Props))
		case "AuthflyNotice":
			h, rerr = af.AuthflyNotice(dec[af.AuthflyNoticeProps](s.Props))
		case "AuthflyConsent":
			h, rerr = af.AuthflyConsent(dec[af.AuthflyConsentProps](s.Props))
		case "AuthflyAccount":
			h, rerr = af.AuthflyAccount(dec[af.AuthflyAccountProps](s.Props))
		default:
			panic("unknown widget " + s.Widget)
		}
		if rerr != nil {
			panic(rerr)
		}
		if err := os.WriteFile(filepath.Join(out, s.Name+".html"), []byte(h), 0o644); err != nil {
			panic(err)
		}
	}
}
