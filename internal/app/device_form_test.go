package app

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/devSealWare/LightIPAM/internal/store"
	"github.com/devSealWare/LightIPAM/internal/ui"
)

func TestDeviceCustomFieldsFromRequest(t *testing.T) {
	values := url.Values{"cf_first": {"  <new value>  "}, "cf_second": {""}, "cf_unknown": {"ignored"}}
	r := httptest.NewRequest("POST", "/devices/123", strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	fields := []store.CustomFieldValue{
		{Def: store.CustomFieldDef{ID: "first"}, Value: "old"},
		{Def: store.CustomFieldDef{ID: "second"}, Value: "old"},
		{Def: store.CustomFieldDef{ID: "third"}, Value: "old"},
	}
	got := deviceCustomFieldsFromRequest(fields, r, "save failed")
	if len(got) != 3 || got[0].Value != "  <new value>  " || got[1].Value != "" || got[2].Value != "old" {
		t.Fatalf("fields = %#v; want submitted values and unchanged omitted field", got)
	}
}

func TestDeviceCustomFieldsRenderOnError(t *testing.T) {
	values := url.Values{"cf_first": {"<draft>"}, "cf_second": {""}, "cf_unknown": {"intruder"}}
	r := httptest.NewRequest("POST", "/devices", strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	fields := []store.CustomFieldValue{
		{Def: store.CustomFieldDef{ID: "first", Name: "First"}, Value: "saved"},
		{Def: store.CustomFieldDef{ID: "second", Name: "Second"}, Value: "saved"},
	}
	w := httptest.NewRecorder()
	if err := ui.Render(w, "device_form.html", ui.PageData{CustomFields: deviceCustomFieldsFromRequest(fields, r, "save failed")}); err != nil {
		t.Fatal(err)
	}
	html := w.Body.String()
	for _, want := range []string{`name="cf_first" value="&lt;draft&gt;"`, `name="cf_second" value=""`} {
		if !strings.Contains(html, want) {
			t.Errorf("render missing %q", want)
		}
	}
	if strings.Contains(html, "intruder") || strings.Contains(html, "cf_unknown") {
		t.Error("unknown custom field rendered")
	}
}

func TestDeviceCustomFieldsIgnoreGETQuery(t *testing.T) {
	r := httptest.NewRequest("GET", "/devices/123/edit?cf_first=attacker", nil)
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	fields := []store.CustomFieldValue{{Def: store.CustomFieldDef{ID: "first"}, Value: "saved"}}
	got := deviceCustomFieldsFromRequest(fields, r, "error")
	if got[0].Value != "saved" {
		t.Fatalf("GET changed field to %q", got[0].Value)
	}
}
