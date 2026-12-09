package tawkto_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	tawkto "github.com/jeffersongoncalves/laravel-go-tawk-to"
)

const id = "0123456789abcdef01234567"

func configured(identifyUsers bool) tawkto.Settings {
	s := settings.Defaults[tawkto.Settings]()
	propertyID := id
	s.PropertyID, s.IdentifyUsers = &propertyID, identifyUsers
	return s
}

func TestRendersTheLoaderAndIdentifiesTheVisitor(t *testing.T) {
	visitor := &tawkto.Visitor{Name: "Ana", Email: "ana@example.com"}
	html := string(tawkto.Script(configured(true), visitor, "n"))
	for _, want := range []string{
		`"https://embed.tawk.to/" + "` + id + `" + "/" + "default";`,
		`Tawk_API.visitor = { name: "Ana", email: "ana@example.com" };`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
	if !strings.HasPrefix(html, `<script nonce="n">`) {
		t.Fatalf("unexpected html:\n%s", html)
	}
	if strings.Contains(string(tawkto.Script(configured(false), visitor, "")), "Tawk_API.visitor") {
		t.Fatal("identified with identify_users off")
	}
}

func TestRendersNothingWithoutValidIDs(t *testing.T) {
	if got := tawkto.Script(settings.Defaults[tawkto.Settings](), nil, ""); got != "" {
		t.Fatalf("Script = %q", got)
	}
	bad := configured(false)
	bad.WidgetID = "a/b"
	if got := tawkto.Script(bad, nil, ""); got != "" {
		t.Fatalf("Script = %q", got)
	}
}

func TestRenderReadsTheStoredSettings(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()

	if html, err := tawkto.Render(ctx, nil); err != nil || html != "" {
		t.Fatalf("Render = %q, %v", html, err)
	}
	if err := settings.Save(ctx, configured(false)); err != nil {
		t.Fatal(err)
	}
	html, err := tawkto.Render(ctx, nil)
	if err != nil || !strings.Contains(string(html), id) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
