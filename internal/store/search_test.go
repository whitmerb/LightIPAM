package store

import (
	"context"
	"testing"
)

func TestSearchDeviceOSFallback(t *testing.T) {
	ctx := context.Background()
	st, pool := newIntegrationStore(t, ctx)
	for _, tc := range []struct {
		id, description, family, detail, want string
	}{
		{"manual", "office printer", "", "", "office printer"},
		{"empty", "", "", "", ""},
		{"family", "description", "Linux", "", "Linux"},
		{"detail", "description", "Linux", "Debian 12", "Debian 12"},
	} {
		mustExec(t, ctx, pool, `INSERT INTO devices (id, name, description, os_family, os_detail) VALUES ($1, $2, $3, $4, $5)`, tc.id, "search-fixture-"+tc.id, tc.description, tc.family, tc.detail)
		t.Run(tc.id, func(t *testing.T) {
			queries := []string{"search-fixture-" + tc.id}
			if tc.description == "office printer" {
				queries = append(queries, "office printer")
			}
			for _, query := range queries {
				got, err := st.Search(ctx, query)
				if err != nil {
					t.Fatalf("Search(%q): %v", query, err)
				}
				if got.Total != 1 || len(got.Devices) != 1 {
					t.Fatalf("Search(%q) = %+v; want one device", query, got)
				}
				want := SearchResult{Label: "search-fixture-" + tc.id, Detail: tc.want, URL: "/devices/" + tc.id}
				if got.Devices[0] != want {
					t.Errorf("Search(%q) device = %+v, want %+v", query, got.Devices[0], want)
				}
			}
		})
	}
}
