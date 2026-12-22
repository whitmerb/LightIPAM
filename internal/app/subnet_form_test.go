package app

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/devSealWare/LightIPAM/internal/store"
	"github.com/devSealWare/LightIPAM/internal/ui"
)

func TestSubnetFormCustomFieldRecovery(t *testing.T) {
	for _, entityID := range []string{"", "existing-subnet"} {
		for _, submitted := range []string{"  new <owner> & team  ", ""} {
			t.Run(entityID+"/"+submitted, func(t *testing.T) {
				fields := []store.CustomFieldValue{
					{Def: store.CustomFieldDef{ID: "owner", Name: "Owner"}, Value: "stored owner"},
					{Def: store.CustomFieldDef{ID: "other", Name: "Other"}, Value: "unchanged"},
				}
				form := url.Values{"cidr": {"invalid"}, "cf_owner": {submitted}, "cf_unknown": {"untrusted field"}}
				r := httptest.NewRequest("POST", "/subnets", strings.NewReader(form.Encode()))
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				_, retained, err := subnetInputFromRequest(r)
				if err == nil {
					t.Fatal("expected invalid CIDR")
				}
				recovered := subnetFormCustomFields(r, fields)
				if recovered[0].Value != submitted {
					t.Fatalf("owner = %q, want submitted %q", recovered[0].Value, submitted)
				}
				if len(recovered) != 2 || recovered[1].Value != "unchanged" {
					t.Fatalf("changed field definitions or omitted field: %+v", recovered)
				}
				w := httptest.NewRecorder()
				if err := ui.Render(w, "subnet_form.html", ui.PageData{Subnet: store.Subnet{ID: entityID}, Form: retained, CustomFields: recovered, Error: "Invalid CIDR"}); err != nil {
					t.Fatal(err)
				}
				body := w.Body.String()
				if !strings.Contains(body, `name="cf_owner"`) || strings.Contains(body, "stored owner") || strings.Contains(body, "untrusted field") {
					t.Fatalf("unexpected recovered form: %s", body)
				}
				if submitted != "" && !strings.Contains(body, "new &lt;owner&gt; &amp; team") {
					t.Fatal("submitted field not safely rendered")
				}
			})
		}
	}
}

func TestSubnetFormCustomFieldsGET(t *testing.T) {
	r := httptest.NewRequest("GET", "/subnets/subnet/edit?cf_owner=query", nil)
	fields := []store.CustomFieldValue{{Def: store.CustomFieldDef{ID: "owner"}, Value: "stored owner"}}
	if got := subnetFormCustomFields(r, fields); got[0].Value != "stored owner" {
		t.Fatalf("GET replaced stored owner: %+v", got)
	}
}
