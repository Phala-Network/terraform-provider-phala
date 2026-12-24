package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	phala "github.com/Phala-Network/phala-cloud/sdks/go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func readBillingBalance(t *testing.T, apiVersion types.String, status int, body string) datasource.ReadResponse {
	t.Helper()
	ctx := t.Context()
	wantVersion := apiVersion.ValueString()
	if apiVersion.IsNull() {
		wantVersion = phala.DefaultAPIVersion
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/api/v1/billing/balance" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
		}
		if got := r.Header.Get("X-Phala-Version"); got != wantVersion {
			t.Errorf("X-Phala-Version = %q, want %q", got, wantVersion)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := New("test")()
	var providerSchema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &providerSchema)
	config := tfsdk.State{Schema: providerSchema.Schema}
	if diags := config.Set(ctx, &phalaProviderModel{
		APIKey:     types.StringValue("phat_test_key"),
		APIPrefix:  types.StringValue(srv.URL + "/api/v1"),
		APIVersion: apiVersion,
	}); diags.HasError() {
		t.Fatal(diags)
	}
	var configured provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config(config)}, &configured)
	if configured.Diagnostics.HasError() {
		t.Fatal(configured.Diagnostics)
	}

	d := NewBillingBalanceDataSource().(datasource.DataSourceWithConfigure)
	var cfg datasource.ConfigureResponse
	d.Configure(ctx, datasource.ConfigureRequest{ProviderData: configured.DataSourceData}, &cfg)
	if cfg.Diagnostics.HasError() {
		t.Fatal(cfg.Diagnostics)
	}
	var schema datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schema)
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema}}
	d.Read(ctx, datasource.ReadRequest{}, &resp)
	return resp
}

func TestBillingBalance(t *testing.T) {
	// Omitted model fields are Terraform nulls, not empty strings or false.
	check := func(t *testing.T, version types.String, body string, want billingBalanceModel) {
		t.Helper()
		resp := readBillingBalance(t, version, http.StatusOK, body)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var got billingBalanceModel
		if diags := resp.State.Get(t.Context(), &got); diags.HasError() {
			t.Fatal(diags)
		}
		if got != want {
			t.Fatalf("billing balance state:\n got: %+v\nwant: %+v", got, want)
		}
	}

	t.Run("legacy ledger with default version", func(t *testing.T) {
		check(t, types.StringNull(), `{
			"balance":"3.379184", "granted_balance":"0", "tier":"LEVEL_1",
			"is_post_paid":false, "outstanding_amount":"1"
		}`, billingBalanceModel{
			ID:                types.StringValue("current"),
			Balance:           types.StringValue("3.379184"),
			GrantedBalance:    types.StringValue("0"),
			Tier:              types.StringValue("LEVEL_1"),
			IsPostPaid:        types.BoolValue(false),
			OutstandingAmount: types.StringValue("1"),
		})
	})

	// Use a synthetic future pin to exercise explicit api_version forwarding.
	snapshotVersion := types.StringValue("2099-01-01")
	for _, tt := range []struct {
		name      string
		balance   string
		workspace string
		stale     bool
	}{
		{"available stale prepaid", "2.379184", "3.379184", true},
		{"zero", "0.000000", "1.000000", false},
		{"negative", "-0.000078", "0.999922", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := fmt.Sprintf(`{
				"balance":%q, "balance_status":"available", "balance_mode":"one_balance",
				"currency":"USD", "workspace_balance":%q, "granted_balance":"0.500000",
				"billing_mode":"prepaid_auto_topup", "outstanding_debt":"1",
				"unbilled_amount":null, "tier":"LEVEL_1", "is_stale":%t,
				"read_at":"2026-01-01T00:00:00.123456+00:00"
			}`, tt.balance, tt.workspace, tt.stale)
			check(t, snapshotVersion, body, billingBalanceModel{
				ID:               types.StringValue("current"),
				Balance:          types.StringValue(tt.balance),
				GrantedBalance:   types.StringValue("0.500000"),
				Tier:             types.StringValue("LEVEL_1"),
				BalanceStatus:    types.StringValue("available"),
				BalanceMode:      types.StringValue("one_balance"),
				Currency:         types.StringValue("USD"),
				WorkspaceBalance: types.StringValue(tt.workspace),
				BillingMode:      types.StringValue("prepaid_auto_topup"),
				OutstandingDebt:  types.StringValue("1"),
				IsStale:          types.BoolValue(tt.stale),
				ReadAt:           types.StringValue("2026-01-01T00:00:00.123456+00:00"),
			})
		})
	}

	t.Run("unavailable postpaid", func(t *testing.T) {
		check(t, snapshotVersion, `{
			"balance":null, "balance_status":"unavailable", "balance_mode":"one_balance",
			"currency":"USD", "workspace_balance":"3.379184", "granted_balance":"0",
			"billing_mode":"post_paid", "outstanding_debt":null,
			"unbilled_amount":"1", "tier":"ENTERPRISE", "is_stale":false,
			"read_at":"2026-01-01T00:00:00Z"
		}`, billingBalanceModel{
			ID:               types.StringValue("current"),
			GrantedBalance:   types.StringValue("0"),
			Tier:             types.StringValue("ENTERPRISE"),
			BalanceStatus:    types.StringValue("unavailable"),
			BalanceMode:      types.StringValue("one_balance"),
			Currency:         types.StringValue("USD"),
			WorkspaceBalance: types.StringValue("3.379184"),
			BillingMode:      types.StringValue("post_paid"),
			UnbilledAmount:   types.StringValue("1"),
			IsStale:          types.BoolValue(false),
			ReadAt:           types.StringValue("2026-01-01T00:00:00Z"),
		})
	})
}

func TestBillingBalanceHTTPErrorDiagnostics(t *testing.T) {
	for _, tt := range []struct {
		status  int
		message string
	}{
		{http.StatusForbidden, "Missing usage:read scope"},
		{http.StatusNotFound, "Workspace not found"},
	} {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			resp := readBillingBalance(t, types.StringNull(), tt.status, fmt.Sprintf(`{"detail":%q}`, tt.message))
			if !resp.Diagnostics.HasError() || len(resp.Diagnostics) != 1 {
				t.Fatalf("expected one error diagnostic, got %v", resp.Diagnostics)
			}
			want := &phala.APIError{StatusCode: tt.status, Message: tt.message}
			if got := resp.Diagnostics[0]; got.Summary() != "Failed to read the workspace balance" || got.Detail() != want.Error() {
				t.Fatalf("unexpected diagnostic: %s: %s, want detail %q", got.Summary(), got.Detail(), want.Error())
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("unexpected state after HTTP %d: %v", tt.status, resp.State.Raw)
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
