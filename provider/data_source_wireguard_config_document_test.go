package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestConfigDocumentApplications(t *testing.T) {
	apps := []interface{}{"com.example.a", "com.example.b"}

	for name, tc := range map[string]struct {
		raw  map[string]interface{}
		want string
	}{
		"none":     {map[string]interface{}{}, "\n[Interface]\n"},
		"excluded": {map[string]interface{}{"excluded_applications": apps}, "\n[Interface]\nExcludedApplications = com.example.a, com.example.b\n"},
		"included": {map[string]interface{}{"included_applications": apps}, "\n[Interface]\nIncludedApplications = com.example.a, com.example.b\n"},
	} {
		t.Run(name, func(t *testing.T) {
			r := dataSourceWireguardConfigDocument()
			if diags := r.Validate(terraform.NewResourceConfigRaw(tc.raw)); diags.HasError() {
				t.Fatalf("unexpected validation error: %v", diags)
			}

			d := schema.TestResourceDataRaw(t, r.Schema, tc.raw)
			if err := dataSourceWireguardConfigDocumentRead(d, nil); err != nil {
				t.Fatal(err)
			}
			if got := d.Get("conf").(string); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConfigDocumentApplicationsConflict(t *testing.T) {
	diags := dataSourceWireguardConfigDocument().Validate(terraform.NewResourceConfigRaw(map[string]interface{}{
		"excluded_applications": []interface{}{"com.example.a"},
		"included_applications": []interface{}{"com.example.b"},
	}))
	if !diags.HasError() {
		t.Fatal("expected a conflict error")
	}
	for _, d := range diags {
		if !strings.Contains(d.Summary+d.Detail, "conflicts with") {
			t.Errorf("unexpected diagnostic: %v", d)
		}
	}
}
