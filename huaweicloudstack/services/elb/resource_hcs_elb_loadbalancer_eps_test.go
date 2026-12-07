package elb

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	huaweiConfig "github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"

	"github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/config"
	golangsdk "github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/sdk/huaweicloud"
)

const testLoadBalancerID = "00000000-0000-0000-0000-000000000001"

// refreshedLoadBalancerState builds the state as it looks after a refresh: every attribute written by
// resourceLoadBalancerV3Read is covered. An empty enterpriseProjectID means the server did not return the field.
// Keep this fixture in sync with the schema and the Read implementation.
func refreshedLoadBalancerState(t *testing.T, enterpriseProjectID string) *terraform.InstanceState {
	t.Helper()

	m := schema.InternalMap(ResourceLoadBalancerV3().Schema)
	raw := &terraform.InstanceState{ID: testLoadBalancerID, Attributes: map[string]string{"id": testLoadBalancerID}}
	d, err := m.Data(raw, nil)
	if err != nil {
		t.Fatalf("failed to build resource data: %s", err)
	}

	values := map[string]interface{}{
		"name":                "lb-test",
		"description":         "",
		"availability_zone":   []interface{}{"az-test"},
		"cross_vpc_backend":   false,
		"vpc_id":              "vpc-test",
		"ipv4_subnet_id":      "subnet-test",
		"ipv6_network_id":     "",
		"ipv4_address":        "192.168.0.10",
		"ipv6_address":        "",
		"l4_flavor_id":        "l4-flavor-test",
		"l7_flavor_id":        "l7-flavor-test",
		"region":              "cn-test-1",
		"autoscaling_enabled": false,
		"min_l7_flavor_id":    "",
		"tags":                map[string]interface{}{},
	}
	for k, v := range values {
		if err := d.Set(k, v); err != nil {
			t.Fatalf("failed to set %q: %s", k, err)
		}
	}
	if err := d.Set("enterprise_project_id", enterpriseProjectID); err != nil {
		t.Fatalf("failed to set enterprise_project_id: %s", err)
	}

	return d.State()
}

// loadBalancerConfig builds a minimal configuration; an empty enterpriseProjectID means the argument is omitted.
func loadBalancerConfig(enterpriseProjectID string) *terraform.ResourceConfig {
	raw := map[string]interface{}{
		"name":              "lb-test",
		"vpc_id":            "vpc-test",
		"ipv4_subnet_id":    "subnet-test",
		"availability_zone": []interface{}{"az-test"},
		"l4_flavor_id":      "l4-flavor-test",
		"l7_flavor_id":      "l7-flavor-test",
	}
	if enterpriseProjectID != "" {
		raw["enterprise_project_id"] = enterpriseProjectID
	}

	return terraform.NewResourceConfigRaw(raw)
}

func loadBalancerDiff(t *testing.T, state *terraform.InstanceState, cfg *terraform.ResourceConfig) *terraform.InstanceDiff {
	t.Helper()

	m := schema.InternalMap(ResourceLoadBalancerV3().Schema)
	diff, err := m.Diff(context.Background(), state, cfg, nil, nil, true)
	if err != nil {
		t.Fatalf("failed to calculate diff: %s", err)
	}

	return diff
}

// changedAttributes lists every changed attribute, so a failing assertion shows what the plan contains.
func changedAttributes(diff *terraform.InstanceDiff) map[string]string {
	if diff == nil {
		return nil
	}

	changed := make(map[string]string, len(diff.Attributes))
	for name, attr := range diff.Attributes {
		changed[name] = fmt.Sprintf("old=%q new=%q requiresNew=%v", attr.Old, attr.New, attr.RequiresNew)
	}

	return changed
}

func newTestHcsConfig(endpoint string) *config.HcsConfig {
	return &config.HcsConfig{
		Config: huaweiConfig.Config{
			Region: "cn-test-1",
			Endpoints: map[string]string{
				"elbv3": endpoint + "/",
				"elbv2": endpoint + "/",
			},
		},
		HcsHwClient: &golangsdk.ProviderClient{ProjectID: "project-test"},
	}
}

// fakeElbServer serves a minimal ELB v3 endpoint that echoes enterprise_project_id, and empty tags.
func fakeElbServer(t *testing.T, enterpriseProjectID string) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/tags") {
			fmt.Fprint(w, `{"tags": []}`)
			return
		}
		fmt.Fprintf(w, `{"loadbalancer": {"id": %q, "name": "lb-test", "vpc_id": "vpc-test",
			"vip_subnet_cidr_id": "subnet-test", "vip_address": "192.168.0.10",
			"availability_zone_list": ["az-test"], "enterprise_project_id": %q}}`,
			testLoadBalancerID, enterpriseProjectID)
	}))
}

// enterprise_project_id is an optional ForceNew + Computed argument: the server decides the value when the
// configuration omits it, so the schema must not set a Default, which would make existing resources look changed.
func TestLoadBalancerEnterpriseProjectIDSchema(t *testing.T) {
	lbSchema := ResourceLoadBalancerV3().Schema["enterprise_project_id"]
	if lbSchema == nil {
		t.Fatal("enterprise_project_id is missing from hcs_elb_loadbalancer schema")
	}
	if !lbSchema.Optional {
		t.Error("enterprise_project_id must be Optional")
	}
	if !lbSchema.Computed {
		t.Error("enterprise_project_id must be Computed, otherwise the value returned by the server cannot be kept")
	}
	if !lbSchema.ForceNew {
		t.Error("enterprise_project_id must be ForceNew, changing it requires a new load balancer")
	}
	if lbSchema.Default != nil {
		t.Errorf("enterprise_project_id must not have a Default, got %#v", lbSchema.Default)
	}
	if lbSchema.DiffSuppressFunc == nil {
		t.Error("enterprise_project_id needs a DiffSuppressFunc to treat an empty string and \"0\" as equivalent")
	}
}

// A load balancer created before the upgrade plans no change at all when the configuration omits the argument.
func TestLoadBalancerEnterpriseProjectIDKeepsExistingResources(t *testing.T) {
	cases := []struct {
		name                string
		enterpriseProjectID string
		dropAttribute       bool
	}{
		{"attribute absent from state", "", true},
		{"server returns an empty string", "", false},
		{"default enterprise project", "0", false},
		{"non-default enterprise project", "1a2b3c4d-0000-0000-0000-000000000000", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := refreshedLoadBalancerState(t, tc.enterpriseProjectID)
			if tc.dropAttribute {
				delete(state.Attributes, "enterprise_project_id")
			}
			diff := loadBalancerDiff(t, state, loadBalancerConfig(""))

			if changed := changedAttributes(diff); len(changed) > 0 {
				t.Fatalf("plan should be empty for an existing load balancer, got changes: %v", changed)
			}
		})
	}
}

// An explicit "0" is equivalent to an omitted value: a server that does not return the field must not turn the
// leftover empty string into a replacement.
func TestLoadBalancerEnterpriseProjectIDDefaultValueIsEquivalent(t *testing.T) {
	state := refreshedLoadBalancerState(t, "")
	delete(state.Attributes, "enterprise_project_id")
	diff := loadBalancerDiff(t, state, loadBalancerConfig("0"))

	if changed := changedAttributes(diff); len(changed) > 0 {
		t.Fatalf("explicit \"0\" should be equivalent to an absent value, got changes: %v", changed)
	}
}

// Changing the enterprise project still replaces the resource: Computed must not swallow ForceNew.
func TestLoadBalancerEnterpriseProjectIDForcesNewOnChange(t *testing.T) {
	state := refreshedLoadBalancerState(t, "0")
	diff := loadBalancerDiff(t, state, loadBalancerConfig("9f8e7d6c-0000-0000-0000-000000000000"))

	attr, ok := diff.Attributes["enterprise_project_id"]
	if !ok || !attr.RequiresNew {
		t.Fatalf("changing enterprise_project_id should require a new load balancer, got %#v", diff.Attributes)
	}
	for name, changed := range changedAttributes(diff) {
		if name == "enterprise_project_id" {
			continue
		}
		if strings.Contains(changed, "requiresNew=true") {
			t.Fatalf("unexpected replacement caused by %s: %s", name, changed)
		}
	}
}

// Read records the value returned by the server, including an empty one: the state mirrors the server response
// and the plan is decided by the schema, not by the read-back.
func TestLoadBalancerEnterpriseProjectIDRead(t *testing.T) {
	cases := []struct {
		name       string
		apiValue   string
		stateValue string
		want       string
	}{
		{"server value replaces the stale value", "0", "1a2b3c4d-0000-0000-0000-000000000000", "0"},
		{"server value fills an empty state", "9f8e7d6c-0000-0000-0000-000000000000", "", "9f8e7d6c-0000-0000-0000-000000000000"},
		{"empty server value clears a configured value", "", "9f8e7d6c-0000-0000-0000-000000000000", ""},
		{"empty server value clears the default value", "", "0", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := fakeElbServer(t, tc.apiValue)
			defer server.Close()

			m := schema.InternalMap(ResourceLoadBalancerV3().Schema)
			d, err := m.Data(refreshedLoadBalancerState(t, tc.stateValue), nil)
			if err != nil {
				t.Fatalf("failed to build resource data: %s", err)
			}

			if diags := resourceLoadBalancerV3Read(context.Background(), d, newTestHcsConfig(server.URL)); diags.HasError() {
				t.Fatalf("read failed: %#v", diags)
			}

			if got := d.Get("enterprise_project_id").(string); got != tc.want {
				t.Fatalf("expected enterprise_project_id %q after read, got %q", tc.want, got)
			}
		})
	}
}

// Internal schema validation: Computed and Default are mutually exclusive, so adding a Default back fails here.
func TestLoadBalancerSchemaIsValid(t *testing.T) {
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{
			"hcs_elb_loadbalancer": ResourceLoadBalancerV3(),
		},
	}

	if err := provider.InternalValidate(); err != nil {
		t.Fatalf("invalid provider schema: %s", err)
	}
}
