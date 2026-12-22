# html/template (Go)

The Go `html/template` widgets live in `packages/ui/htmltemplate`: UI8Kit 3 primitives installed by `npx ui8kit@3` (registry 3.7.1; CLI-owned, never edited), the Authfly skin and middle layer, and the six widgets. Zero external Go dependencies (stdlib only). Go module `github.com/authfly/authkit/packages/ui/htmltemplate`; point it at your checkout with a `replace` directive.

::preview sign-in

The preview is rendered by the `html/template` set; all nine targets render the same DOM (parity over 20 states, see [Primitives and parity](../codegen.md)).

## Module

```text
require github.com/authfly/authkit/packages/ui/htmltemplate v0.0.0
replace github.com/authfly/authkit/packages/ui/htmltemplate => ./packages/ui/htmltemplate
```

## Render a widget

```go
import af "github.com/authfly/authkit/packages/ui/htmltemplate/authfly"

html, err := af.AuthflySignIn(af.AuthflySignInProps{
	Id: "signin", Title: "Sign in", Text: "Welcome back.", Action: "/auth/sign-in", Csrf: csrf,
	Method: "password", Identifier: "any", Social: "none",
	Labels: map[string]any{"identifier": "Email or username", "password": "Password", "submit": "Sign in"},
})
```

The package exports the typed widget renderers (`af.AuthflySignIn`, `af.AuthflySignUp`, `af.AuthflyRequest`, `af.AuthflyNotice`, `af.AuthflyConsent`, `af.AuthflyAccount`), `af.Funcs()` (combining `ui.Funcs()` with Authfly helpers), and `af.Parse(t)` to embed the component and widget `{{define}}` blocks into your own `html/template`.

## Backend

The widgets render plain HTML forms; the field names and states are the [form contract](../contract.md). Point `action` at your own route and handle the post in any backend. The Authfly server (github.com/authfly/cli) renders these same widgets as hosted pages.

## Styles

Tailwind v4 from the shared theme, scanning the primitives and the Authfly layer (no `kit.css` in UI8Kit 3):

```css
@import "../packages/ui/react/src/styles/theme.css";
@source "../packages/ui/htmltemplate/ui";
@source "../packages/ui/htmltemplate/authfly";
```
