package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestBillingBalance(t *testing.T) {
	for _, tt := range []struct {
		name     string
		response string
	}{
		{"legacy", `{"balance":"3.379184","granted_balance":"0","is_post_paid":false,"outstanding_amount":"1","tier":"LEVEL_1"}`},
		{"snapshot", `{"balance":null,"balance_status":"unavailable","balance_mode":"one_balance","currency":"USD","workspace_balance":"3.379184","granted_balance":"0","billing_mode":"post_paid","outstanding_debt":null,"unbilled_amount":"1","tier":"ENTERPRISE","is_stale":false,"read_at":"2026-01-01T00:00:00Z"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/billing/balance" || r.Header.Get("X-Phala-Version") != "2026-01-21" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				_, _ = w.Write([]byte(tt.response))
			}))
			defer srv.Close()
			d := NewBillingBalanceDataSource().(datasource.DataSourceWithConfigure)
			cfg := datasource.ConfigureResponse{}
			d.Configure(ctx, datasource.ConfigureRequest{ProviderData: newTestPhalaClient(t, srv.URL+"/api/v1")}, &cfg)
			if cfg.Diagnostics.HasError() {
				t.Fatal(cfg.Diagnostics)
			}
			var schema datasource.SchemaResponse
			d.Schema(ctx, datasource.SchemaRequest{}, &schema)
			resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema}}
			d.Read(ctx, datasource.ReadRequest{}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var state billingBalanceModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatal(diags)
			}
			if tt.name == "legacy" {
				if state.Balance.ValueString() != "3.379184" || !state.BalanceStatus.IsNull() || !state.IsStale.IsNull() || state.IsPostPaid.IsNull() {
					t.Fatalf("unexpected legacy state: %+v", state)
				}
			} else if !state.Balance.IsNull() || state.BalanceStatus.ValueString() != "unavailable" || state.WorkspaceBalance.ValueString() != "3.379184" || !state.OutstandingDebt.IsNull() || state.IsStale.IsNull() || !state.IsPostPaid.IsNull() {
				t.Fatalf("unexpected snapshot: %+v", state)
			}
		})
	}
}

func TestAccountCreditBalanceRemainsTheAuthLedger(t *testing.T) {
	for _, body := range []string{`{"credits":{"balance":"3.379184"}}`, `{}`} {
		ctx := context.Background()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/auth/me" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			_, _ = w.Write([]byte(body))
		}))
		d := &accountDataSource{client: newTestPhalaClient(t, srv.URL+"/api/v1")}
		var schema datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &schema)
		resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema}}
		d.Read(ctx, datasource.ReadRequest{}, &resp)
		srv.Close()
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var state accountDataSourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatal(diags)
		}
		if body == "{}" && !state.CreditBalance.IsNull() || body != "{}" && state.CreditBalance.ValueString() != "3.379184" {
			t.Fatalf("unexpected credit_balance: %v", state.CreditBalance)
		}
	}
}
