package provider

import (
	"context"

	phala "github.com/Phala-Network/phala-cloud/sdks/go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &billingBalanceDataSource{}
var _ datasource.DataSourceWithConfigure = &billingBalanceDataSource{}

type billingBalanceDataSource struct {
	client *phala.Client
}

type billingBalanceModel struct {
	ID                types.String `tfsdk:"id"`
	Balance           types.String `tfsdk:"balance"`
	GrantedBalance    types.String `tfsdk:"granted_balance"`
	Tier              types.String `tfsdk:"tier"`
	BalanceStatus     types.String `tfsdk:"balance_status"`
	BalanceMode       types.String `tfsdk:"balance_mode"`
	Currency          types.String `tfsdk:"currency"`
	WorkspaceBalance  types.String `tfsdk:"workspace_balance"`
	BillingMode       types.String `tfsdk:"billing_mode"`
	OutstandingDebt   types.String `tfsdk:"outstanding_debt"`
	UnbilledAmount    types.String `tfsdk:"unbilled_amount"`
	IsStale           types.Bool   `tfsdk:"is_stale"`
	ReadAt            types.String `tfsdk:"read_at"`
	IsPostPaid        types.Bool   `tfsdk:"is_post_paid"`
	OutstandingAmount types.String `tfsdk:"outstanding_amount"`
}

func NewBillingBalanceDataSource() datasource.DataSource {
	return &billingBalanceDataSource{}
}

func (d *billingBalanceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_billing_balance"
}

func (d *billingBalanceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read the current workspace balance with the `usage:read` scope. Amounts are decimal strings. Older API versions return only the ledger fields and leave snapshot fields null.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Stable identifier for the current workspace balance.",
			},
			"balance": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Balance in USD, or null when unavailable. On older API versions this is the workspace ledger only.",
			},
			"granted_balance": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Gifted credits in USD.",
			},
			"tier": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Workspace tier.",
			},
			"balance_status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the balance is available or unavailable.",
			},
			"balance_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Balance mode: standard or one_balance.",
			},
			"currency": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Currency of the balance snapshot (USD).",
			},
			"workspace_balance": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Workspace ledger balance in USD.",
			},
			"billing_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Billing mode: prepaid, prepaid_auto_topup, or post_paid.",
			},
			"outstanding_debt": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Outstanding debt in USD. Null for postpaid workspaces.",
			},
			"unbilled_amount": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unbilled usage in USD. Null for prepaid workspaces.",
			},
			"is_stale": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "True when an upstream read failed and the snapshot uses cached data.",
			},
			"read_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UTC time when the snapshot was generated.",
			},
			"is_post_paid": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the workspace uses postpaid billing. Older API versions only.",
			},
			"outstanding_amount": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Outstanding amount in USD. Older API versions only.",
			},
		},
	}
}

func (d *billingBalanceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*phala.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", "Expected *phala.Client while configuring the billing balance data source.")
		return
	}
	d.client = client
}

func (d *billingBalanceDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	balance, err := d.client.GetBillingBalance(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read the workspace balance", err.Error())
		return
	}
	state := billingBalanceModel{
		ID:                types.StringValue("current"),
		Balance:           types.StringPointerValue(balance.Balance),
		GrantedBalance:    types.StringValue(balance.GrantedBalance),
		Tier:              types.StringValue(balance.Tier),
		BalanceStatus:     types.StringPointerValue(balance.BalanceStatus),
		BalanceMode:       types.StringPointerValue(balance.BalanceMode),
		Currency:          types.StringPointerValue(balance.Currency),
		WorkspaceBalance:  types.StringPointerValue(balance.WorkspaceBalance),
		BillingMode:       types.StringPointerValue(balance.BillingMode),
		OutstandingDebt:   types.StringPointerValue(balance.OutstandingDebt),
		UnbilledAmount:    types.StringPointerValue(balance.UnbilledAmount),
		IsStale:           types.BoolPointerValue(balance.IsStale),
		ReadAt:            types.StringPointerValue(balance.ReadAt),
		IsPostPaid:        types.BoolPointerValue(balance.IsPostPaid),
		OutstandingAmount: types.StringPointerValue(balance.OutstandingAmount),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
