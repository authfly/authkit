# Authfly UI — Go html/template

Stdlib-only Go `html/template` Authfly widgets and middle-layer components built on UI8Kit 3 (`@ui8kit/registry@3.7.1`).

## Usage

```go
import (
	af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"
)

// Register FuncMap (includes ui.Funcs() + Authfly helpers) and parse embedded templates:
t := template.Must(af.Parse(template.New("app").Funcs(af.Funcs())))

// Or call typed widget renderers directly from Go:
html, err := af.AuthflySignIn(af.AuthflySignInProps{Id: "login", Title: "Sign in", ...})
```
