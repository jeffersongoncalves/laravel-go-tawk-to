// Package tawkto renders the Tawk.to live chat for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same tawk_to group as the PHP package.
// [Render] returns the HTML for your layout.
package tawkto

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the tawk_to settings group.
type Settings struct {
	// PropertyID is the Tawk.to property ID (24 hex chars). Anything else = no script.
	PropertyID *string `json:"property_id"`
	// WidgetID is the widget ID from the embed code, usually "default".
	WidgetID string `json:"widget_id"`
	// IdentifyUsers sends the signed-in user's name and email to the chat.
	IdentifyUsers bool `json:"identify_users"`
	// OnlyWhenOpen is kept for the PHP app (laravel-open-hours); the Go module always renders.
	OnlyWhenOpen bool `json:"only_when_open"`
}

// Group is the settings group, shared with the PHP package.
func (Settings) Group() string { return "tawk_to" }

// Defaults are the PHP settings migration's values.
func (Settings) Defaults() Settings { return Settings{WidgetID: "default"} }

// IsConfigured reports a 24-hex-char property ID and an alphanumeric widget ID.
func (s Settings) IsConfigured() bool {
	return s.PropertyID != nil && len(*s.PropertyID) == 24 && only(*s.PropertyID, "0123456789abcdefABCDEF") &&
		s.WidgetID != "" && only(s.WidgetID, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
}

func only(text, chars string) bool {
	return strings.Trim(text, chars) == ""
}

// Visitor is the signed-in user sent to the chat when IdentifyUsers is on.
type Visitor struct {
	Name  string
	Email string
}

// Script returns the Tawk.to widget loader, or "" without valid IDs. nonce "" = no nonce.
func Script(s Settings, visitor *Visitor, nonce string) template.HTML {
	if !s.IsConfigured() {
		return ""
	}
	identify := ""
	if visitor != nil && s.IdentifyUsers && strings.TrimSpace(visitor.Email) != "" {
		identify = fmt.Sprintf("\n    Tawk_API.visitor = { name: %s, email: %s };", js(visitor.Name), js(visitor.Email))
	}
	return template.HTML(fmt.Sprintf(`<script%s>
    var Tawk_API = Tawk_API || {}, Tawk_LoadStart = new Date();%s
    (function () {
        var s1 = document.createElement("script"), s0 = document.getElementsByTagName("script")[0];
        s1.async = true;
        s1.src = "https://embed.tawk.to/" + %s + "/" + %s;
        s1.charset = "UTF-8";
        s1.setAttribute("crossorigin", "*");
        s0.parentNode.insertBefore(s1, s0);
    })();
</script>`, nonceAttribute(nonce), identify, js(*s.PropertyID), js(s.WidgetID)))
}

// Render returns [Script] with the stored settings and the request's CSP nonce. Pass the
// signed-in user, or nil. It fails when the settings can't be read.
func Render(ctx context.Context, visitor *Visitor) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, visitor, vite.CSPNonce(ctx)), nil
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + escaper.Replace(nonce) + `"`
}

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
	var out strings.Builder
	for _, r := range strings.TrimSuffix(b.String(), "\n") {
		if strings.ContainsRune("<>&'", r) {
			fmt.Fprintf(&out, `\u%04X`, r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
