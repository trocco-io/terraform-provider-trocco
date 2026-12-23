package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"terraform-provider-trocco/internal/client"
	"terraform-provider-trocco/internal/provider/model"
	"terraform-provider-trocco/internal/provider/model/connection"

	planModifier "terraform-provider-trocco/internal/provider/planmodifier"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/samber/lo"
)

var (
	_ resource.Resource                = &connectionResource{}
	_ resource.ResourceWithConfigure   = &connectionResource{}
	_ resource.ResourceWithImportState = &connectionResource{}
)

type connectionResourceModel struct {
	// Common Fields
	ConnectionType  types.String `tfsdk:"connection_type"`
	ID              types.Int64  `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	ResourceGroupID types.Int64  `tfsdk:"resource_group_id"`
	CreatedAt       types.String `tfsdk:"created_at"`
	CreatedBy       types.Object `tfsdk:"created_by"`

	// BigQuery Fields
	ProjectID                        types.String `tfsdk:"project_id"`
	ServiceAccountJSONKey            types.String `tfsdk:"service_account_json_key"`
	IsWorkloadIdentityFederation     types.Bool   `tfsdk:"is_workload_identity_federation"`
	WorkloadIdentityFederationConfig types.String `tfsdk:"workload_identity_federation_config"`

	// Snowflake Fields
	Host       types.String `tfsdk:"host"`
	UserName   types.String `tfsdk:"user_name"`
	Role       types.String `tfsdk:"role"`
	AuthMethod types.String `tfsdk:"auth_method"`
	Password   types.String `tfsdk:"password"`
	PrivateKey types.String `tfsdk:"private_key"`

	// GCS Fields
	ApplicationName     types.String `tfsdk:"application_name"`
	ServiceAccountEmail types.String `tfsdk:"service_account_email"`

	// MySQL Fields
	Port    types.Int64         `tfsdk:"port"`
	SSL     *connection.SSL     `tfsdk:"ssl"`
	Gateway *connection.Gateway `tfsdk:"gateway"`

	// PostgreSQL Fields
	Driver types.String `tfsdk:"driver"`

	// S3 Fields
	AWSAuthType   types.String              `tfsdk:"aws_auth_type"`
	AWSIAMUser    *connection.AWSIAMUser    `tfsdk:"aws_iam_user"`
	AWSAssumeRole *connection.AWSAssumeRole `tfsdk:"aws_assume_role"`

	// Salesforce Fields
	SecurityToken types.String `tfsdk:"security_token"`
	AuthEndPoint  types.String `tfsdk:"auth_end_point"`

	// Kintone Fields
	Domain            types.String `tfsdk:"domain"`
	LoginMethod       types.String `tfsdk:"login_method"`
	Token             types.String `tfsdk:"token"`
	Username          types.String `tfsdk:"username"`
	BasicAuthUsername types.String `tfsdk:"basic_auth_username"`
	BasicAuthPassword types.String `tfsdk:"basic_auth_password"`
	// Kintone client certificate (PFX). The API never returns the certificate or its
	// password, so both are kept from plan/state.
	ClientCertificateEnabled  types.Bool   `tfsdk:"client_certificate_enabled"`
	ClientCertificate         types.String `tfsdk:"client_certificate"`
	ClientCertificatePassword types.String `tfsdk:"client_certificate_password"`

	// SFTP Fields
	SecretKey             types.String `tfsdk:"secret_key"`
	SecretKeyPassphrase   types.String `tfsdk:"secret_key_passphrase"`
	UserDirectoryIsRoot   types.Bool   `tfsdk:"user_directory_is_root"`
	WindowsServer         types.Bool   `tfsdk:"windows_server"`
	SSHTunnelID           types.Int64  `tfsdk:"ssh_tunnel_id"`
	AWSPrivatelinkEnabled types.Bool   `tfsdk:"aws_privatelink_enabled"`
	// Databricks Fields
	ServerHostname      types.String `tfsdk:"server_hostname"`
	HttpPath            types.String `tfsdk:"http_path"`
	AuthType            types.String `tfsdk:"auth_type"`
	PersonalAccessToken types.String `tfsdk:"personal_access_token"`
	OAuth2ClientID      types.String `tfsdk:"oauth2_client_id"`
	OAuth2ClientSecret  types.String `tfsdk:"oauth2_client_secret"`

	// MongoDB Fields
	ConnectionStringFormat   types.String `tfsdk:"connection_string_format"`
	ReadPreference           types.String `tfsdk:"read_preference"`
	AuthSource               types.String `tfsdk:"auth_source"`
	ReplicaSet               types.String `tfsdk:"replica_set"`
	ReadPreferenceTags       types.List   `tfsdk:"read_preference_tags"`
	StrictReadPreferenceTags types.Bool   `tfsdk:"strict_read_preference_tags"`

	// Redshift Fields
	AWSAccessKeyID     types.String `tfsdk:"aws_access_key_id"`
	AWSSecretAccessKey types.String `tfsdk:"aws_secret_access_key"`
	SSLEnabled         types.Bool   `tfsdk:"ssl_enabled"`

	// Oracle Fields
	TnsAdminOra   types.String `tfsdk:"tns_admin_ora"`
	WalletFile    types.String `tfsdk:"wallet_file"`
	HasWalletFile types.Bool   `tfsdk:"has_wallet_file"`
	SSLCA         types.String `tfsdk:"ssl_ca"`

	// Marketo Fields
	MarketoAccountID       types.String `tfsdk:"account_id"`
	MarketoClientID        types.String `tfsdk:"client_id"`
	MarketoClientSecret    types.String `tfsdk:"client_secret"`
	MarketoHasClientSecret types.Bool   `tfsdk:"has_client_secret"`
	MarketoAPIMaxCallCount types.Int64  `tfsdk:"api_max_call_count"`

	// START [GENERATOR:CONNECTION_FIELDS]
	APIKey types.String `tfsdk:"api_key"`
	// END [GENERATOR:CONNECTION_FIELDS]

	// Custom Connector Fields
	CustomConnectorID types.Int64 `tfsdk:"custom_connector_id"`
	Scopes            types.List  `tfsdk:"scopes"`
	Authorized        types.Bool  `tfsdk:"authorized"`
}

// created_by is computed-only, so it is unknown in the plan on create.
// It is held as types.Object because the framework cannot read an unknown value into a pointer to a struct.
var connectionCreatedByAttrTypes = map[string]attr.Type{
	"id":    types.Int64Type,
	"email": types.StringType,
}

func newConnectionCreatedByModel(createdBy *client.ConnectionCreatedBy) types.Object {
	if createdBy == nil {
		return types.ObjectNull(connectionCreatedByAttrTypes)
	}

	return types.ObjectValueMust(connectionCreatedByAttrTypes, map[string]attr.Value{
		"id":    types.Int64Value(createdBy.ID),
		"email": types.StringValue(createdBy.Email),
	})
}

func (m *connectionResourceModel) ToCreateConnectionInput() *client.CreateConnectionInput {
	input := &client.CreateConnectionInput{
		// Common Fields
		Name:            m.Name.ValueString(),
		Description:     m.Description.ValueStringPointer(),
		ResourceGroupID: model.NewNullableInt64(m.ResourceGroupID),

		// BigQuery Fields
		ProjectID:                        m.ProjectID.ValueStringPointer(),
		ServiceAccountJSONKey:            m.ServiceAccountJSONKey.ValueStringPointer(),
		IsWorkloadIdentityFederation:     m.IsWorkloadIdentityFederation.ValueBoolPointer(),
		WorkloadIdentityFederationConfig: parseWifConfig(m.WorkloadIdentityFederationConfig.ValueStringPointer()),

		// Snowflake Fields
		Host:       m.Host.ValueStringPointer(),
		UserName:   m.UserName.ValueStringPointer(),
		Role:       m.Role.ValueStringPointer(),
		AuthMethod: m.AuthMethod.ValueStringPointer(),
		Password:   m.Password.ValueStringPointer(),
		PrivateKey: m.PrivateKey.ValueStringPointer(),

		// GCS Fields
		ApplicationName:     m.ApplicationName.ValueStringPointer(),
		ServiceAccountEmail: m.ServiceAccountEmail.ValueStringPointer(),

		// MySQL Fields
		Port: model.NewNullableInt64(m.Port),

		// Salesforce Fields
		SecurityToken: m.SecurityToken.ValueStringPointer(),
		AuthEndPoint:  m.AuthEndPoint.ValueStringPointer(),

		// S3 Fields
		AWSAuthType: m.AWSAuthType.ValueStringPointer(),

		// PostgreSQL Fields
		Driver: model.NewNullableString(m.Driver),

		// Kintone
		Domain:                    m.Domain.ValueStringPointer(),
		LoginMethod:               m.LoginMethod.ValueStringPointer(),
		Token:                     m.Token.ValueStringPointer(),
		Username:                  model.NewNullableString(m.Username),
		BasicAuthUsername:         model.NewNullableString(m.BasicAuthUsername),
		BasicAuthPassword:         model.NewNullableString(m.BasicAuthPassword),
		ClientCertificateEnabled:  m.ClientCertificateEnabled.ValueBoolPointer(),
		ClientCertificate:         model.NewNullableString(m.ClientCertificate),
		ClientCertificatePassword: model.NewNullableString(m.ClientCertificatePassword),

		// SFTP Fields
		SecretKey:             m.SecretKey.ValueStringPointer(),
		SecretKeyPassphrase:   m.SecretKeyPassphrase.ValueStringPointer(),
		UserDirectoryIsRoot:   m.UserDirectoryIsRoot.ValueBoolPointer(),
		WindowsServer:         m.WindowsServer.ValueBoolPointer(),
		SSHTunnelID:           model.NewNullableInt64(m.SSHTunnelID),
		AWSPrivatelinkEnabled: m.AWSPrivatelinkEnabled.ValueBoolPointer(),
		// Databricks Fields
		ServerHostname:      m.ServerHostname.ValueStringPointer(),
		HttpPath:            m.HttpPath.ValueStringPointer(),
		AuthType:            m.AuthType.ValueStringPointer(),
		PersonalAccessToken: model.NewNullableString(m.PersonalAccessToken),
		OAuth2ClientID:      model.NewNullableString(m.OAuth2ClientID),
		OAuth2ClientSecret:  model.NewNullableString(m.OAuth2ClientSecret),

		// MongoDB Fields
		ConnectionStringFormat:   model.NewNullableString(m.ConnectionStringFormat),
		ReadPreference:           model.NewNullableString(m.ReadPreference),
		AuthSource:               model.NewNullableString(m.AuthSource),
		ReplicaSet:               model.NewNullableString(m.ReplicaSet),
		StrictReadPreferenceTags: model.NewNullableBool(m.StrictReadPreferenceTags),

		// Oracle Fields
		TnsAdminOra: m.TnsAdminOra.ValueStringPointer(),
		WalletFile:  m.WalletFile.ValueStringPointer(),
		SSLCA:       m.SSLCA.ValueStringPointer(),

		// START [GENERATOR:CONNECTION_INPUT]
		APIKey: m.APIKey.ValueStringPointer(),
		// END [GENERATOR:CONNECTION_INPUT]

		// Custom Connector Fields
		CustomConnectorID: m.CustomConnectorID.ValueInt64Pointer(),
	}

	// ReadPreferenceTags
	if !m.ReadPreferenceTags.IsNull() && !m.ReadPreferenceTags.IsUnknown() {
		tags := readPreferenceTagsFromList(m.ReadPreferenceTags)
		input.ReadPreferenceTags = &tags
	}

	// Scopes (Custom Connector)
	if !m.Scopes.IsNull() && !m.Scopes.IsUnknown() {
		scopes := scopesFromList(m.Scopes)
		input.Scopes = &scopes
	}

	// SSL Fields
	switch {
	case m.SSL != nil:
		input.SSL = model.NewNullableBool(types.BoolValue(true))
		input.SSLCA = m.SSL.CA.ValueStringPointer()
		input.SSLCert = m.SSL.Cert.ValueStringPointer()
		input.SSLClientCa = m.SSL.Cert.ValueStringPointer()
		input.SSLKey = m.SSL.Key.ValueStringPointer()
		input.SSLClientKey = m.SSL.Key.ValueStringPointer()
		input.SSLMode = model.NewNullableString(m.SSL.SSLMode)
	case !m.SSLEnabled.IsNull() && !m.SSLEnabled.IsUnknown():
		input.SSL = model.NewNullableBool(m.SSLEnabled)
	default:
		input.SSL = model.NewNullableBool(types.BoolValue(false))
	}

	// Gateway Fields
	if m.Gateway != nil {
		input.GatewayEnabled = model.NewNullableBool(types.BoolValue(true))
		input.GatewayHost = m.Gateway.Host.ValueStringPointer()
		input.GatewayPort = model.NewNullableInt64(m.Gateway.Port)
		input.GatewayUserName = m.Gateway.UserName.ValueStringPointer()
		input.GatewayPassword = m.Gateway.Password.ValueStringPointer()
		input.GatewayKey = m.Gateway.Key.ValueStringPointer()
		input.GatewayKeyPassphrase = m.Gateway.KeyPassphrase.ValueStringPointer()
	} else {
		input.GatewayEnabled = model.NewNullableBool(types.BoolValue(false))
	}

	// AWS IAM User Fields
	if m.AWSIAMUser != nil {
		input.AWSAccessKeyID = m.AWSIAMUser.AccessKeyID.ValueStringPointer()
		input.AWSSecretAccessKey = m.AWSIAMUser.SecretAccessKey.ValueStringPointer()
	}

	// Redshift AWS Fields
	if !m.AWSAccessKeyID.IsNull() {
		input.AWSAccessKeyID = m.AWSAccessKeyID.ValueStringPointer()
	}
	if !m.AWSSecretAccessKey.IsNull() {
		input.AWSSecretAccessKey = m.AWSSecretAccessKey.ValueStringPointer()
	}

	// AWS Assume Role Fields
	if m.AWSAssumeRole != nil {
		input.AWSAssumeRoleAccountID = m.AWSAssumeRole.AccountID.ValueStringPointer()
		input.AWSAssumeRoleName = m.AWSAssumeRole.AccountRoleName.ValueStringPointer()
	}

	// Marketo Fields
	input.AccountID = m.MarketoAccountID.ValueStringPointer()
	input.ClientID = m.MarketoClientID.ValueStringPointer()
	input.ClientSecret = m.MarketoClientSecret.ValueStringPointer()
	input.APIMaxCallCount = model.NewNullableInt64(m.MarketoAPIMaxCallCount)

	return input
}

func (m *connectionResourceModel) ToUpdateConnectionInput() *client.UpdateConnectionInput {
	input := &client.UpdateConnectionInput{
		// Common Fields
		Name:            m.Name.ValueStringPointer(),
		Description:     m.Description.ValueStringPointer(),
		ResourceGroupID: model.NewNullableInt64(m.ResourceGroupID),

		// BigQuery Fields
		ProjectID:                        m.ProjectID.ValueStringPointer(),
		ServiceAccountJSONKey:            m.ServiceAccountJSONKey.ValueStringPointer(),
		IsWorkloadIdentityFederation:     m.IsWorkloadIdentityFederation.ValueBoolPointer(),
		WorkloadIdentityFederationConfig: parseWifConfig(m.WorkloadIdentityFederationConfig.ValueStringPointer()),

		// Snowflake Fields
		Host:       model.NewNullableString(m.Host),
		UserName:   m.UserName.ValueStringPointer(),
		Role:       m.Role.ValueStringPointer(),
		AuthMethod: m.AuthMethod.ValueStringPointer(),
		Password:   m.Password.ValueStringPointer(),
		PrivateKey: m.PrivateKey.ValueStringPointer(),

		// GCS Fields
		ApplicationName:     m.ApplicationName.ValueStringPointer(),
		ServiceAccountEmail: m.ServiceAccountEmail.ValueStringPointer(),

		// MySQL Fields
		Port: model.NewNullableInt64(m.Port),

		// Salesforce Fields
		SecurityToken: m.SecurityToken.ValueStringPointer(),
		AuthEndPoint:  m.AuthEndPoint.ValueStringPointer(),

		// S3 Fields
		AWSAuthType: m.AWSAuthType.ValueStringPointer(),

		// PostgreSQL Fields
		Driver: model.NewNullableString(m.Driver),

		// Kintone
		Domain:                    m.Domain.ValueStringPointer(),
		LoginMethod:               m.LoginMethod.ValueStringPointer(),
		Token:                     m.Token.ValueStringPointer(),
		Username:                  model.NewNullableString(m.Username),
		BasicAuthUsername:         model.NewNullableString(m.BasicAuthUsername),
		BasicAuthPassword:         model.NewNullableString(m.BasicAuthPassword),
		ClientCertificateEnabled:  m.ClientCertificateEnabled.ValueBoolPointer(),
		ClientCertificate:         model.NewNullableString(m.ClientCertificate),
		ClientCertificatePassword: model.NewNullableString(m.ClientCertificatePassword),

		// SFTP Fields
		SecretKey:             m.SecretKey.ValueStringPointer(),
		SecretKeyPassphrase:   m.SecretKeyPassphrase.ValueStringPointer(),
		UserDirectoryIsRoot:   m.UserDirectoryIsRoot.ValueBoolPointer(),
		WindowsServer:         m.WindowsServer.ValueBoolPointer(),
		SSHTunnelID:           model.NewNullableInt64(m.SSHTunnelID),
		AWSPrivatelinkEnabled: m.AWSPrivatelinkEnabled.ValueBoolPointer(),
		// Databricks Fields
		ServerHostname:      m.ServerHostname.ValueStringPointer(),
		HttpPath:            m.HttpPath.ValueStringPointer(),
		AuthType:            m.AuthType.ValueStringPointer(),
		PersonalAccessToken: model.NewNullableString(m.PersonalAccessToken),
		OAuth2ClientID:      model.NewNullableString(m.OAuth2ClientID),
		OAuth2ClientSecret:  model.NewNullableString(m.OAuth2ClientSecret),

		// MongoDB Fields
		ConnectionStringFormat:   model.NewNullableString(m.ConnectionStringFormat),
		ReadPreference:           model.NewNullableString(m.ReadPreference),
		AuthSource:               model.NewNullableString(m.AuthSource),
		ReplicaSet:               model.NewNullableString(m.ReplicaSet),
		StrictReadPreferenceTags: model.NewNullableBool(m.StrictReadPreferenceTags),

		// Oracle Fields
		TnsAdminOra: model.NewNullableString(m.TnsAdminOra),
		WalletFile:  model.NewNullableString(m.WalletFile),
		SSLCA:       m.SSLCA.ValueStringPointer(),

		// START [GENERATOR:CONNECTION_INPUT]
		APIKey: m.APIKey.ValueStringPointer(),
		// END [GENERATOR:CONNECTION_INPUT]
	}

	// ReadPreferenceTags
	if !m.ReadPreferenceTags.IsNull() && !m.ReadPreferenceTags.IsUnknown() {
		tags := readPreferenceTagsFromList(m.ReadPreferenceTags)
		input.ReadPreferenceTags = &tags
	}

	// Scopes (Custom Connector)
	if !m.Scopes.IsNull() && !m.Scopes.IsUnknown() {
		scopes := scopesFromList(m.Scopes)
		input.Scopes = &scopes
	}

	// SSL Fields
	switch {
	case m.SSL != nil:
		input.SSL = model.NewNullableBool(types.BoolValue(true))
		input.SSLCA = m.SSL.CA.ValueStringPointer()
		input.SSLCert = m.SSL.Cert.ValueStringPointer()
		input.SSLKey = m.SSL.Key.ValueStringPointer()
		input.SSLClientCa = m.SSL.Cert.ValueStringPointer()
		input.SSLClientKey = m.SSL.Key.ValueStringPointer()
		input.SSLMode = model.NewNullableString(m.SSL.SSLMode)
	case !m.SSLEnabled.IsNull() && !m.SSLEnabled.IsUnknown():
		input.SSL = model.NewNullableBool(m.SSLEnabled)
	default:
		input.SSL = model.NewNullableBool(types.BoolValue(false))
	}

	// Gateway Fields
	if m.Gateway != nil {
		input.GatewayEnabled = model.NewNullableBool(types.BoolValue(true))
		input.GatewayHost = m.Gateway.Host.ValueStringPointer()
		input.GatewayPort = model.NewNullableInt64(m.Gateway.Port)
		input.GatewayUserName = m.Gateway.UserName.ValueStringPointer()
		input.GatewayPassword = m.Gateway.Password.ValueStringPointer()
		input.GatewayKey = m.Gateway.Key.ValueStringPointer()
		input.GatewayKeyPassphrase = m.Gateway.KeyPassphrase.ValueStringPointer()
	} else {
		input.GatewayEnabled = model.NewNullableBool(types.BoolValue(false))
	}

	// AWS IAM User Fields
	if m.AWSIAMUser != nil {
		input.AWSAccessKeyID = m.AWSIAMUser.AccessKeyID.ValueStringPointer()
		input.AWSSecretAccessKey = m.AWSIAMUser.SecretAccessKey.ValueStringPointer()
	}

	// Redshift AWS Fields
	if !m.AWSAccessKeyID.IsNull() {
		input.AWSAccessKeyID = m.AWSAccessKeyID.ValueStringPointer()
	}
	if !m.AWSSecretAccessKey.IsNull() {
		input.AWSSecretAccessKey = m.AWSSecretAccessKey.ValueStringPointer()
	}

	// AWS Assume Role Fields
	if m.AWSAssumeRole != nil {
		input.AWSAssumeRoleAccountID = m.AWSAssumeRole.AccountID.ValueStringPointer()
		input.AWSAssumeRoleName = m.AWSAssumeRole.AccountRoleName.ValueStringPointer()
	}

	// Marketo Fields
	input.AccountID = m.MarketoAccountID.ValueStringPointer()
	input.ClientID = m.MarketoClientID.ValueStringPointer()
	input.ClientSecret = m.MarketoClientSecret.ValueStringPointer()
	input.APIMaxCallCount = model.NewNullableInt64(m.MarketoAPIMaxCallCount)

	return input
}

type connectionResource struct {
	client *client.TroccoClient
}

func NewConnectionResource() resource.Resource {
	return &connectionResource{}
}

func (r *connectionResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = fmt.Sprintf("%s_connection", req.ProviderTypeName)
}

func (r *connectionResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.TroccoClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = c
}

// Connection types whose SSL setting is the ssl_enabled boolean instead of the ssl block.
var sslEnabledConnectionTypes = []string{"redshift", "sqlserver", "oracle"}

// ssl_enabled is computed, so connection types that do not use it must store null instead of unknown.
func sslEnabledState(connectionType types.String, ssl *bool, fallback types.Bool) types.Bool {
	if lo.Contains(sslEnabledConnectionTypes, connectionType.ValueString()) {
		return types.BoolPointerValue(ssl)
	}
	if fallback.IsUnknown() {
		return types.BoolNull()
	}
	return fallback
}

var supportedConnectionTypes = []string{
	"bigquery",
	"snowflake",
	"gcs",
	"google_spreadsheets",
	"mysql",
	"salesforce",
	"s3",
	"postgresql",
	"sqlserver",
	"google_analytics4",
	"kintone",
	"sftp",
	"databricks",
	"mongodb",
	"google_drive",
	"redshift",
	"oracle",
	"marketo",
	"pagerduty",
	"custom_connector",
}

func (r *connectionResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Provides a TROCCO connection resource.",
		Attributes: map[string]schema.Attribute{
			// Common Fields
			"connection_type": schema.StringAttribute{
				MarkdownDescription: fmt.Sprintf(
					"The type of the connection. It must be one of %s.",
					strings.Join(
						lo.Map(supportedConnectionTypes, func(s string, _ int) string {
							return fmt.Sprintf("`%s`", s)
						}),
						", ",
					),
				),
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(supportedConnectionTypes...),
				},
			},
			"id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the connection.",
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the connection.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtMost(255),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the connection.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"resource_group_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the resource group the connection belongs to.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},

			"created_at": schema.StringAttribute{
				MarkdownDescription: "The time the connection was created, as an ISO 8601 string in JST (UTC+9).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by": schema.SingleNestedAttribute{
				MarkdownDescription: "The user who created the connection.",
				Computed:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"id": schema.Int64Attribute{
						MarkdownDescription: "The ID of the user.",
						Computed:            true,
					},
					"email": schema.StringAttribute{
						MarkdownDescription: "The email address of the user.",
						Computed:            true,
					},
				},
			},

			// BigQuery Fields
			"project_id": schema.StringAttribute{
				MarkdownDescription: "BigQuery, GCS: A GCP project ID.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"service_account_json_key": schema.StringAttribute{
				MarkdownDescription: "BigQuery, Google Sheets, Google Analytics4, Google Drive: A GCP service account key.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"is_workload_identity_federation": schema.BoolAttribute{
				MarkdownDescription: "BigQuery: Whether the connection uses Workload Identity Federation authentication. Set to `true` for WIF, `false` for Service Account authentication.",
				Optional:            true,
			},
			"workload_identity_federation_config": schema.StringAttribute{
				MarkdownDescription: "BigQuery: The Workload Identity Federation configuration as a JSON string. Required when `is_workload_identity_federation` is true.",
				Optional:            true,
				Sensitive:           false,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},

			// Snowflake Fields
			"host": schema.StringAttribute{
				MarkdownDescription: "Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The host of a (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) account.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"user_name": schema.StringAttribute{
				MarkdownDescription: "Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The name of a (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) user.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"role": schema.StringAttribute{
				MarkdownDescription: "Snowflake: A role attached to the Snowflake user.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"auth_method": schema.StringAttribute{
				MarkdownDescription: "Snowflake: The authentication method for the Snowflake user. It must be one of `key_pair` or `user_password`. MongoDB: The authentication method. It must be one of `auto`, `mongodb-cr`, or `scram-sha-1`. Salesforce: The authentication method. It must be one of `user_password`, `oauth` or `oauth_eca`. A connection authenticating with `oauth` or `oauth_eca` can only be created on the TROCCO screen, and is brought under Terraform with import.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("key_pair", "user_password", "auto", "mongodb-cr", "scram-sha-1", "oauth", "oauth_eca"),
				},
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The password for the (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) user.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"private_key": schema.StringAttribute{
				MarkdownDescription: "Snowflake: A private key for the Snowflake user.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},

			// GCS Fields
			"application_name": schema.StringAttribute{
				MarkdownDescription: "GCS: Application name.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"service_account_email": schema.StringAttribute{
				MarkdownDescription: "GCS: A GCP service account email.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},

			// MySQL Fields
			"port": schema.Int64Attribute{
				MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB, Redshift: The port of the (MySQL, PostgreSQL, SQL Server, MongoDB, Redshift) server.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
					int64validator.AtMost(65535),
				},
			},

			"ssl": schema.SingleNestedAttribute{
				MarkdownDescription: "MySQL, PostgreSQL: SSL configuration.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"ca": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL: CA certificate",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
						Computed: true,
						Default:  stringdefault.StaticString(""),
					},
					"cert": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL: Certificate (CRT file)",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
						Computed: true,
						Default:  stringdefault.StaticString(""),
					},
					"key": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL: Key (KEY file)",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
						Computed: true,
						Default:  stringdefault.StaticString(""),
					},
					"ssl_mode": schema.StringAttribute{
						MarkdownDescription: "PostgreSQL: SSL connection mode.",
						Optional:            true,
						Validators: []validator.String{
							stringvalidator.OneOf("require", "verify-ca"),
						},
					},
				},
			},
			"gateway": schema.SingleNestedAttribute{
				MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB, Redshift: Whether to connect via SSH",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"host": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB: SSH Host",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
					"port": schema.Int64Attribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB: SSH Port",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
							int64validator.AtMost(65535),
						},
					},
					"user_name": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB: SSH User",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
					"password": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB, Kintone: SSH Password",
						Optional:            true,
						Computed:            true,
						Sensitive:           true,
						Default:             stringdefault.StaticString(""),
					},
					"key": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB: SSH Private Key",
						Optional:            true,
						Computed:            true,
						Sensitive:           true,
						Default:             stringdefault.StaticString(""),
					},
					"key_passphrase": schema.StringAttribute{
						MarkdownDescription: "MySQL, PostgreSQL, SQL Server, MongoDB: SSH Private Key Passphrase",
						Optional:            true,
						Computed:            true,
						Sensitive:           true,
						Default:             stringdefault.StaticString(""),
					},
				},
			},

			// Salesforce Fields
			"security_token": schema.StringAttribute{
				MarkdownDescription: "Salesforce: Security token.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"auth_end_point": schema.StringAttribute{
				MarkdownDescription: "Salesforce: Authentication endpoint. It is required when `auth_method` is `user_password`, and is not accepted for `oauth` or `oauth_eca`, for which the API reports it as null.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},

			// S3 Fields
			"aws_auth_type": schema.StringAttribute{
				MarkdownDescription: "S3: The authentication type for the S3 connection. It must be one of `iam_user` or `assume_role`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("iam_user", "assume_role"),
				},
			},
			"aws_iam_user": schema.SingleNestedAttribute{
				MarkdownDescription: "S3: IAM User configuration.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						MarkdownDescription: "S3: The access key ID for the S3 connection.",
						Optional:            true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
					"secret_access_key": schema.StringAttribute{
						MarkdownDescription: "S3: The secret access key for the S3 connection.",
						Optional:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
				},
			},
			"aws_assume_role": schema.SingleNestedAttribute{
				MarkdownDescription: "S3: AssumeRole configuration.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"account_id": schema.StringAttribute{
						MarkdownDescription: "S3: The account ID for the AssumeRole configuration.",
						Optional:            true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
					"role_name": schema.StringAttribute{
						MarkdownDescription: "S3: The account role name for the AssumeRole configuration.",
						Optional:            true,
						Validators: []validator.String{
							stringvalidator.UTF8LengthAtLeast(1),
						},
					},
				},
			},

			// PostgreSQL Fields
			"driver": schema.StringAttribute{
				MarkdownDescription: `Snowflake, MySQL, PostgreSQL, SQL Server, Oracle: The name of a Database driver.
  - MySQL: null, mysql_connector_java_5_1_49
  - Snowflake: null, snowflake_jdbc_3_14_2, snowflake_jdbc_3_17_0, snowflake_jdbc_3_24_2, snowflake_jdbc_4_4_1
  - PostgreSQL: postgresql_42_5_1, postgresql_42_7_4, postgresql_9_4_1205_jdbc41
  - SQL Server: ms_sqlserver_jdbc_driver_8_2, ms_sqlserver_jdbc_driver_12_6, ms_sqlserver_jdbc_driver_13_4, jtds_driver_1_3_1
  - Oracle: 12c-ojdbc7.jar, 19c-ojdbc8.jar, 26ai-ojdbc8.jar (required for Oracle)
`,
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						// MySQL
						"mysql_connector_java_5_1_49",
						// Snowflake
						"snowflake_jdbc_3_14_2",
						"snowflake_jdbc_3_17_0",
						"snowflake_jdbc_3_24_2",
						"snowflake_jdbc_4_4_1",
						// PostgreSQL
						"postgresql_42_5_1",
						"postgresql_42_7_4",
						"postgresql_9_4_1205_jdbc41",
						// SQL Server
						"ms_sqlserver_jdbc_driver_8_2",
						"ms_sqlserver_jdbc_driver_12_6",
						"ms_sqlserver_jdbc_driver_13_4",
						"jtds_driver_1_3_1",
						// Oracle
						"12c-ojdbc7.jar",
						"19c-ojdbc8.jar",
						"26ai-ojdbc8.jar",
					),
				},
			},

			// Kintone Fields
			"domain": schema.StringAttribute{
				MarkdownDescription: "Kintone: Domain.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"login_method": schema.StringAttribute{
				MarkdownDescription: "Kintone: Login Method",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("username_and_password", "token"),
				},
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Kintone: The name of a user.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "Kintone: Token.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"basic_auth_username": schema.StringAttribute{
				MarkdownDescription: "Kintone: Basic Auth Username",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"basic_auth_password": schema.StringAttribute{
				MarkdownDescription: "Kintone: Basic Auth Password",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"client_certificate_enabled": schema.BoolAttribute{
				MarkdownDescription: "Kintone: Whether a client certificate is registered (read-only). Derived from `client_certificate`; a diff means it was changed outside Terraform.",
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.KintoneClientCertificateEnabledPlanModifier{},
				},
			},
			"client_certificate": schema.StringAttribute{
				MarkdownDescription: "Kintone: The client certificate as a base64-encoded PFX file, used to connect through kintone secure access.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"client_certificate_password": schema.StringAttribute{
				MarkdownDescription: "Kintone: The password of the PFX file. Requires `client_certificate`.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			// Databricks Fields
			"server_hostname": schema.StringAttribute{
				MarkdownDescription: "Databricks: The host of a (Databricks) account.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"http_path": schema.StringAttribute{
				MarkdownDescription: "Databricks: The HTTP Path for the Databricks connection.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"auth_type": schema.StringAttribute{
				MarkdownDescription: "Databricks: The Auth Type for the Databricks connection. It must be one of `pat` or `oauth-m2m`. Custom Connector: read-only, reflects the auth type (`api_key` or `oauth2`) of the referenced custom connector definition.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					planModifier.ConnectionStateForUnknownStringPlanModifier{},
				},
				Validators: []validator.String{
					stringvalidator.OneOf("pat", "oauth-m2m"),
				},
			},
			"personal_access_token": schema.StringAttribute{
				MarkdownDescription: "Databricks: The Personal Access Token for the Databricks connection.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"oauth2_client_id": schema.StringAttribute{
				MarkdownDescription: "Databricks, Custom Connector: The OAuth2 Client ID for the connection.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"oauth2_client_secret": schema.StringAttribute{
				MarkdownDescription: "Databricks, Custom Connector: The OAuth2 Client Secret for the connection.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},

			// MongoDB Fields
			"connection_string_format": schema.StringAttribute{
				MarkdownDescription: "MongoDB: Connection string format. It must be one of `standard` or `dns_seed_list`. Default is `standard`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("standard", "dns_seed_list"),
				},
				PlanModifiers: []planmodifier.String{
					planModifier.ConditionalStringDefault("standard", "mongodb"),
				},
			},
			"read_preference": schema.StringAttribute{
				MarkdownDescription: "MongoDB: Read preference. It must be one of `primary`, `primaryPreferred`, `secondary`, `secondaryPreferred`, or `nearest`. Default is `primary`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("primary", "primaryPreferred", "secondary", "secondaryPreferred", "nearest"),
				},
				PlanModifiers: []planmodifier.String{
					planModifier.ConditionalStringDefault("primary", "mongodb"),
				},
			},
			"auth_source": schema.StringAttribute{
				MarkdownDescription: "MongoDB: Authentication database name.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"replica_set": schema.StringAttribute{
				MarkdownDescription: "MongoDB: Replica set name. Recommended when `read_preference` is not `primary`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"read_preference_tags": schema.ListAttribute{
				MarkdownDescription: "MongoDB: Read preference tag sets. A two-dimensional array where each element is a list of objects with `key` and `value` attributes.",
				Optional:            true,
				Computed:            true,
				ElementType: types.ListType{
					ElemType: types.ObjectType{
						AttrTypes: map[string]attr.Type{
							"key":   types.StringType,
							"value": types.StringType,
						},
					},
				},
				PlanModifiers: []planmodifier.List{
					planModifier.ConditionalEmptyListDefault("mongodb"),
				},
			},
			"strict_read_preference_tags": schema.BoolAttribute{
				MarkdownDescription: "MongoDB: Whether to enable strict mode for read preference tag matching. Default is `false`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConditionalBooleanDefault(false, "mongodb"),
				},
			},
			// SFTP Fields
			"secret_key": schema.StringAttribute{
				MarkdownDescription: "SFTP: RSA private key for authentication.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"secret_key_passphrase": schema.StringAttribute{
				MarkdownDescription: "SFTP: Passphrase for the RSA private key.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"user_directory_is_root": schema.BoolAttribute{
				MarkdownDescription: "SFTP: Whether the user directory is root. Default is true.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConditionalBooleanDefault(true, "sftp"),
				},
			},
			"windows_server": schema.BoolAttribute{
				MarkdownDescription: "SFTP: Whether the server is a Windows server. Default is false.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConditionalBooleanDefault(false, "sftp"),
				},
			},
			"ssh_tunnel_id": schema.Int64Attribute{
				MarkdownDescription: "SFTP, Redshift, Oracle: SSH tunnel ID. Required when aws_privatelink_enabled is true.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"aws_privatelink_enabled": schema.BoolAttribute{
				MarkdownDescription: "SFTP, Redshift, Oracle: Whether AWS PrivateLink is enabled. Default is false.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConditionalBooleanDefault(false, "sftp", "redshift", "oracle"),
				},
			},
			// Redshift Fields
			"aws_access_key_id": schema.StringAttribute{
				MarkdownDescription: "Redshift: AWS access key ID.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"aws_secret_access_key": schema.StringAttribute{
				MarkdownDescription: "Redshift: AWS secret access key.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"ssl_enabled": schema.BoolAttribute{
				MarkdownDescription: "Redshift, SQL Server, Oracle: Whether SSL is enabled. Default is false.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConditionalBooleanDefault(false, sslEnabledConnectionTypes...),
				},
			},
			// Oracle Fields
			"tns_admin_ora": schema.StringAttribute{
				MarkdownDescription: "Oracle: Contents of tnsnames.ora for TNS naming. If specified, `host`, `port` are ignored. Mutually exclusive with `host`/`port`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"wallet_file": schema.StringAttribute{
				MarkdownDescription: "Oracle: Oracle Wallet file (`cwallet.sso`) for Autonomous Database connection, base64-encoded. Write-only; use `has_wallet_file` to check if set.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"has_wallet_file": schema.BoolAttribute{
				MarkdownDescription: "Oracle: Whether a wallet file is set (read-only).",
				Computed:            true,
			},
			"ssl_ca": schema.StringAttribute{
				MarkdownDescription: "Oracle: SSL CA certificate. Write-only; the value is not returned by the API.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			// Marketo Fields
			"account_id": schema.StringAttribute{
				MarkdownDescription: "Marketo: Marketo account identifier.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"client_id": schema.StringAttribute{
				MarkdownDescription: "Marketo: Marketo REST API client ID.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"client_secret": schema.StringAttribute{
				MarkdownDescription: "Marketo: Marketo REST API client secret.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"has_client_secret": schema.BoolAttribute{
				MarkdownDescription: "Marketo: Whether a client secret is set (read-only).",
				Computed:            true,
			},
			"api_max_call_count": schema.Int64Attribute{
				MarkdownDescription: "Marketo: API call limit. Default is 1000.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			// START [GENERATOR:CONNECTION_SCHEMA]
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "API Key",
			},
			// END [GENERATOR:CONNECTION_SCHEMA]

			// Custom Connector Fields
			"custom_connector_id": schema.Int64Attribute{
				MarkdownDescription: "Custom Connector: The ID of the custom connector definition (`trocco_custom_connector_input`/`trocco_custom_connector_output`) to use. Required when `connection_type` is `custom_connector`. Changing this value forces recreation of the connection.",
				Optional:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"scopes": schema.ListAttribute{
				MarkdownDescription: "Custom Connector: OAuth2 scopes. When specified on update, this fully replaces the existing scope list; omitting it keeps the scopes stored on the server. Computed because the server always returns a (possibly empty) list for an `oauth2` definition, which would otherwise conflict with an unset configuration.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				PlanModifiers: []planmodifier.List{
					planModifier.ConnectionStateForUnknownListPlanModifier{},
				},
			},
			"authorized": schema.BoolAttribute{
				MarkdownDescription: "Custom Connector: Whether the OAuth2 credentials have been verified through the authorization flow (read-only). A connection created through the API is always `false`, regardless of `grant_type`, since the API does not validate the credentials; completing the authorization flow in the TROCCO UI is what turns it `true`. Changing `oauth2_client_id` or `oauth2_client_secret` resets it to `false`. Null when the referenced custom connector definition uses `api_key` authentication (the concept does not apply).",
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					planModifier.ConnectionAuthorizedPlanModifier{},
				},
			},
		},
	}
}

func (r *connectionResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	plan := &connectionResourceModel{}
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn, err := r.client.CreateConnection(
		plan.ConnectionType.ValueString(),
		plan.ToCreateConnectionInput(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Creating connection",
			fmt.Sprintf("Unable to create connection, got error: %s", err),
		)
		return
	}

	newState := connectionResourceModel{
		// Common Fields
		ConnectionType:  plan.ConnectionType,
		ID:              types.Int64Value(conn.ID),
		Name:            types.StringPointerValue(conn.Name),
		Description:     types.StringPointerValue(conn.Description),
		ResourceGroupID: types.Int64PointerValue(conn.ResourceGroupID),
		CreatedAt:       types.StringPointerValue(conn.CreatedAt),
		CreatedBy:       newConnectionCreatedByModel(conn.CreatedBy),

		// BigQuery Fields
		ProjectID:                        types.StringPointerValue(conn.ProjectID),
		ServiceAccountJSONKey:            plan.ServiceAccountJSONKey,
		IsWorkloadIdentityFederation:     plan.IsWorkloadIdentityFederation,
		WorkloadIdentityFederationConfig: plan.WorkloadIdentityFederationConfig,

		// Snowflake Fields
		Host:       types.StringPointerValue(conn.Host),
		UserName:   types.StringPointerValue(conn.UserName),
		Role:       types.StringPointerValue(conn.Role),
		AuthMethod: types.StringPointerValue(conn.AuthMethod),
		Password:   plan.Password,
		PrivateKey: plan.PrivateKey,

		// GCS Fields
		ApplicationName:     types.StringPointerValue(conn.ApplicationName),
		ServiceAccountEmail: plan.ServiceAccountEmail,

		// MySQL Fields
		Port: types.Int64PointerValue(conn.Port),

		// SSL Fields
		SSL: plan.SSL,

		// Gateway Fields
		Gateway: plan.Gateway,

		// Salesforce Fields
		SecurityToken: plan.SecurityToken,
		AuthEndPoint:  types.StringPointerValue(conn.AuthEndPoint),

		// S3 Fields
		AWSAuthType:   types.StringPointerValue(conn.AWSAuthType),
		AWSIAMUser:    plan.AWSIAMUser,
		AWSAssumeRole: connection.NewAWSAssumeRole(conn),

		// PostgreSQL Fields
		Driver: types.StringPointerValue(conn.Driver),

		// Kintone
		Domain:                    types.StringPointerValue(conn.Domain),
		LoginMethod:               types.StringPointerValue(conn.LoginMethod),
		Token:                     plan.Token,
		Username:                  types.StringPointerValue(conn.Username),
		BasicAuthUsername:         types.StringPointerValue(conn.BasicAuthUsername),
		BasicAuthPassword:         plan.BasicAuthPassword,
		ClientCertificateEnabled:  types.BoolPointerValue(conn.ClientCertificateEnabled),
		ClientCertificate:         plan.ClientCertificate,
		ClientCertificatePassword: plan.ClientCertificatePassword,

		// SFTP Fields
		SecretKey:             plan.SecretKey,
		SecretKeyPassphrase:   plan.SecretKeyPassphrase,
		UserDirectoryIsRoot:   types.BoolPointerValue(conn.UserDirectoryIsRoot),
		WindowsServer:         types.BoolPointerValue(conn.WindowsServer),
		SSHTunnelID:           types.Int64PointerValue(conn.SSHTunnelID),
		AWSPrivatelinkEnabled: types.BoolPointerValue(conn.AWSPrivatelinkEnabled),
		// Databricks Fields
		ServerHostname:      types.StringPointerValue(conn.ServerHostname),
		HttpPath:            types.StringPointerValue(conn.HttpPath),
		AuthType:            types.StringPointerValue(conn.AuthType),
		PersonalAccessToken: plan.PersonalAccessToken,
		OAuth2ClientID:      plan.OAuth2ClientID,
		OAuth2ClientSecret:  plan.OAuth2ClientSecret,

		// MongoDB Fields
		ConnectionStringFormat:   types.StringPointerValue(conn.ConnectionStringFormat),
		ReadPreference:           types.StringPointerValue(conn.ReadPreference),
		AuthSource:               types.StringPointerValue(conn.AuthSource),
		ReplicaSet:               types.StringPointerValue(conn.ReplicaSet),
		ReadPreferenceTags:       readPreferenceTagsToList(conn.ReadPreferenceTags),
		StrictReadPreferenceTags: types.BoolPointerValue(conn.StrictReadPreferenceTags),

		// Redshift Fields
		AWSAccessKeyID:     types.StringPointerValue(conn.AWSAccessKeyID),
		AWSSecretAccessKey: plan.AWSSecretAccessKey,
		SSLEnabled:         sslEnabledState(plan.ConnectionType, conn.SSL, plan.SSLEnabled),

		// Marketo Fields
		MarketoAccountID:       types.StringPointerValue(conn.AccountID),
		MarketoClientID:        types.StringPointerValue(conn.ClientID),
		MarketoClientSecret:    plan.MarketoClientSecret,
		MarketoHasClientSecret: types.BoolPointerValue(conn.HasClientSecret),
		MarketoAPIMaxCallCount: types.Int64PointerValue(conn.APIMaxCallCount),

		// START [GENERATOR:CONNECTION_STATE_CREATE]
		APIKey: plan.APIKey,
		// END [GENERATOR:CONNECTION_STATE_CREATE]

		// Oracle Fields
		TnsAdminOra:   types.StringPointerValue(conn.TnsAdminOra),
		WalletFile:    plan.WalletFile,
		HasWalletFile: types.BoolPointerValue(conn.HasWalletFile),
		SSLCA:         plan.SSLCA,

		// Custom Connector Fields
		CustomConnectorID: types.Int64PointerValue(conn.CustomConnectorID),
		Scopes:            scopesToList(conn.Scopes),
		Authorized:        types.BoolPointerValue(conn.Authorized),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

// workloadIdentityFederationConfigState returns the configuration the API
// holds. The API returns it as an object while the attribute is a JSON string,
// so the one already in the state is kept when it means the same thing. That
// way the formatting a user wrote is not rewritten on every read.
func workloadIdentityFederationConfigState(apiConfig interface{}, stateConfig types.String) types.String {
	if apiConfig == nil {
		return types.StringNull()
	}

	encoded, err := json.Marshal(apiConfig)
	if err != nil {
		return stateConfig
	}

	if !stateConfig.IsNull() && !stateConfig.IsUnknown() && sameJSON(stateConfig.ValueString(), string(encoded)) {
		return stateConfig
	}
	return types.StringValue(string(encoded))
}

// sameJSON reports whether two JSON documents mean the same thing, ignoring
// how they are written.
func sameJSON(left, right string) bool {
	var leftValue, rightValue interface{}
	if json.Unmarshal([]byte(left), &leftValue) != nil || json.Unmarshal([]byte(right), &rightValue) != nil {
		return false
	}
	return reflect.DeepEqual(leftValue, rightValue)
}

// isWorkloadIdentityFederationState returns the flag to store. The API reports
// it for every BigQuery connection, so taking the response as-is would turn an
// omitted attribute into false and leave a diff behind on every plan. It is
// therefore taken from the response only when the connection does use Workload
// Identity Federation, or when the attribute was set in the first place.
func isWorkloadIdentityFederationState(apiValue *bool, stateValue types.Bool) types.Bool {
	if apiValue != nil && *apiValue {
		return types.BoolValue(true)
	}
	if stateValue.IsNull() || stateValue.IsUnknown() {
		return stateValue
	}
	return types.BoolPointerValue(apiValue)
}

// connectionTypesReportingGateway are the connection types whose API reports the
// gateway host, port and user name. The rest report gateway_enabled alone.
var connectionTypesReportingGateway = map[string]struct{}{
	"mongodb":  {},
	"oracle":   {},
	"redshift": {},
}

// gatewayState returns the gateway settings to store. Where the API reports the
// host, port and user name, they are taken from the response so that an import
// fills them in instead of leaving them empty. The password, key and passphrase
// are never reported, so the ones already in the state are kept.
func gatewayState(connectionType string, conn *client.Connection, stateGateway *connection.Gateway) *connection.Gateway {
	if _, ok := connectionTypesReportingGateway[connectionType]; !ok {
		return stateGateway
	}
	if conn.GatewayEnabled == nil || !*conn.GatewayEnabled {
		return nil
	}

	gateway := &connection.Gateway{
		Host:     types.StringPointerValue(conn.GatewayHost),
		Port:     types.Int64PointerValue(conn.GatewayPort),
		UserName: types.StringPointerValue(conn.GatewayUserName),
	}
	if stateGateway != nil {
		gateway.Password = stateGateway.Password
		gateway.Key = stateGateway.Key
		gateway.KeyPassphrase = stateGateway.KeyPassphrase
	}
	return gateway
}

func (m *connectionResourceModel) NewGateway() *connection.Gateway {
	if m.Gateway == nil {
		return nil
	}
	return &connection.Gateway{
		Host:          m.Gateway.Host,
		Port:          m.Gateway.Port,
		UserName:      m.Gateway.UserName,
		Password:      m.Gateway.Password,
		Key:           m.Gateway.Key,
		KeyPassphrase: m.Gateway.KeyPassphrase,
	}
}

func (r *connectionResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	state := &connectionResourceModel{}
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan := &connectionResourceModel{}
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connection, err := r.client.UpdateConnection(
		state.ConnectionType.ValueString(),
		state.ID.ValueInt64(),
		plan.ToUpdateConnectionInput(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Updating connection",
			fmt.Sprintf("Unable to update connection, got error: %s", err),
		)
		return
	}

	newState := connectionResourceModel{
		// Common Fields
		ConnectionType:  state.ConnectionType,
		ID:              types.Int64Value(connection.ID),
		Name:            types.StringPointerValue(connection.Name),
		Description:     types.StringPointerValue(connection.Description),
		ResourceGroupID: types.Int64PointerValue(connection.ResourceGroupID),
		CreatedAt:       types.StringPointerValue(connection.CreatedAt),
		CreatedBy:       newConnectionCreatedByModel(connection.CreatedBy),

		// BigQuery Fields
		ProjectID:                        types.StringPointerValue(connection.ProjectID),
		ServiceAccountJSONKey:            plan.ServiceAccountJSONKey,
		IsWorkloadIdentityFederation:     plan.IsWorkloadIdentityFederation,
		WorkloadIdentityFederationConfig: plan.WorkloadIdentityFederationConfig,

		// Snowflake Fields
		Host:       types.StringPointerValue(connection.Host),
		UserName:   types.StringPointerValue(connection.UserName),
		Role:       types.StringPointerValue(connection.Role),
		AuthMethod: types.StringPointerValue(connection.AuthMethod),
		Password:   plan.Password,
		PrivateKey: plan.PrivateKey,

		// GCS Fields
		ApplicationName:     types.StringPointerValue(connection.ApplicationName),
		ServiceAccountEmail: plan.ServiceAccountEmail,

		// MySQL Fields
		Port:    types.Int64PointerValue(connection.Port),
		SSL:     plan.SSL,
		Gateway: plan.Gateway,

		// Salesforce Fields
		SecurityToken: plan.SecurityToken,
		AuthEndPoint:  types.StringPointerValue(connection.AuthEndPoint),

		// S3 Fields
		AWSAuthType:   types.StringPointerValue(connection.AWSAuthType),
		AWSIAMUser:    plan.AWSIAMUser,
		AWSAssumeRole: plan.AWSAssumeRole,

		// PostgreSQL Fields
		Driver: types.StringPointerValue(connection.Driver),

		// Kintone
		Domain:                    types.StringPointerValue(connection.Domain),
		LoginMethod:               types.StringPointerValue(connection.LoginMethod),
		Token:                     plan.Token,
		Username:                  types.StringPointerValue(connection.Username),
		BasicAuthUsername:         types.StringPointerValue(connection.BasicAuthUsername),
		BasicAuthPassword:         plan.BasicAuthPassword,
		ClientCertificateEnabled:  types.BoolPointerValue(connection.ClientCertificateEnabled),
		ClientCertificate:         plan.ClientCertificate,
		ClientCertificatePassword: plan.ClientCertificatePassword,

		// SFTP Fields
		SecretKey:             plan.SecretKey,
		SecretKeyPassphrase:   plan.SecretKeyPassphrase,
		UserDirectoryIsRoot:   types.BoolPointerValue(connection.UserDirectoryIsRoot),
		WindowsServer:         types.BoolPointerValue(connection.WindowsServer),
		SSHTunnelID:           types.Int64PointerValue(connection.SSHTunnelID),
		AWSPrivatelinkEnabled: types.BoolPointerValue(connection.AWSPrivatelinkEnabled),
		// Databricks Fields
		ServerHostname:      types.StringPointerValue(connection.ServerHostname),
		HttpPath:            types.StringPointerValue(connection.HttpPath),
		AuthType:            types.StringPointerValue(connection.AuthType),
		PersonalAccessToken: plan.PersonalAccessToken,
		OAuth2ClientID:      plan.OAuth2ClientID,
		OAuth2ClientSecret:  plan.OAuth2ClientSecret,

		// MongoDB Fields
		ConnectionStringFormat:   types.StringPointerValue(connection.ConnectionStringFormat),
		ReadPreference:           types.StringPointerValue(connection.ReadPreference),
		AuthSource:               types.StringPointerValue(connection.AuthSource),
		ReplicaSet:               types.StringPointerValue(connection.ReplicaSet),
		ReadPreferenceTags:       readPreferenceTagsToList(connection.ReadPreferenceTags),
		StrictReadPreferenceTags: types.BoolPointerValue(connection.StrictReadPreferenceTags),

		// Redshift Fields
		AWSAccessKeyID:     types.StringPointerValue(connection.AWSAccessKeyID),
		AWSSecretAccessKey: plan.AWSSecretAccessKey,
		SSLEnabled:         sslEnabledState(plan.ConnectionType, connection.SSL, plan.SSLEnabled),

		// Marketo Fields
		MarketoAccountID:       types.StringPointerValue(connection.AccountID),
		MarketoClientID:        types.StringPointerValue(connection.ClientID),
		MarketoClientSecret:    plan.MarketoClientSecret,
		MarketoHasClientSecret: types.BoolPointerValue(connection.HasClientSecret),
		MarketoAPIMaxCallCount: types.Int64PointerValue(connection.APIMaxCallCount),

		// START [GENERATOR:CONNECTION_STATE_UPDATE]
		APIKey: plan.APIKey,
		// END [GENERATOR:CONNECTION_STATE_UPDATE]

		// Oracle Fields
		TnsAdminOra:   types.StringPointerValue(connection.TnsAdminOra),
		WalletFile:    plan.WalletFile,
		HasWalletFile: types.BoolPointerValue(connection.HasWalletFile),
		SSLCA:         plan.SSLCA,

		// Custom Connector Fields
		CustomConnectorID: types.Int64PointerValue(connection.CustomConnectorID),
		Scopes:            scopesToList(connection.Scopes),
		Authorized:        types.BoolPointerValue(connection.Authorized),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *connectionResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	state := &connectionResourceModel{}
	resp.Diagnostics.Append(req.State.Get(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn, err := r.client.GetConnection(
		state.ConnectionType.ValueString(),
		state.ID.ValueInt64(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Reading connection",
			fmt.Sprintf("Unable to read connection, got error: %s", err),
		)
		return
	}

	sslEnabled := sslEnabledState(state.ConnectionType, conn.SSL, state.SSLEnabled)

	newState := connectionResourceModel{
		// Common Fields
		ConnectionType:  state.ConnectionType,
		ID:              types.Int64Value(conn.ID),
		Name:            types.StringPointerValue(conn.Name),
		Description:     types.StringPointerValue(conn.Description),
		ResourceGroupID: types.Int64PointerValue(conn.ResourceGroupID),
		CreatedAt:       types.StringPointerValue(conn.CreatedAt),
		CreatedBy:       newConnectionCreatedByModel(conn.CreatedBy),

		// BigQuery Fields
		ProjectID:                        types.StringPointerValue(conn.ProjectID),
		ServiceAccountJSONKey:            state.ServiceAccountJSONKey,
		IsWorkloadIdentityFederation:     isWorkloadIdentityFederationState(conn.IsWorkloadIdentityFederation, state.IsWorkloadIdentityFederation),
		WorkloadIdentityFederationConfig: workloadIdentityFederationConfigState(conn.WorkloadIdentityFederationConfig, state.WorkloadIdentityFederationConfig),

		// Snowflake Fields
		Host:       types.StringPointerValue(conn.Host),
		UserName:   types.StringPointerValue(conn.UserName),
		Role:       types.StringPointerValue(conn.Role),
		AuthMethod: types.StringPointerValue(conn.AuthMethod),
		Password:   state.Password,
		PrivateKey: state.PrivateKey,

		// GCS Fields
		ApplicationName: types.StringPointerValue(conn.ApplicationName),
		// The API does not return this value, so the one in the state is kept.
		ServiceAccountEmail: state.ServiceAccountEmail,

		// MySQL Fields
		Port: types.Int64PointerValue(conn.Port),
		SSL:  state.SSL,
		Gateway: gatewayState(state.ConnectionType.ValueString(), conn, state.Gateway),

		// Salesforce Fields
		SecurityToken: state.SecurityToken,
		AuthEndPoint:  types.StringPointerValue(conn.AuthEndPoint),

		// S3 Fields
		AWSAuthType: types.StringPointerValue(conn.AWSAuthType),
		// The API does not return the access key, so the one in the state is kept.
		AWSIAMUser:    state.AWSIAMUser,
		AWSAssumeRole: connection.NewAWSAssumeRole(conn),

		// PostgreSQL Fields
		Driver: types.StringPointerValue(conn.Driver),

		// Kintone Fields
		Domain:                    types.StringPointerValue(conn.Domain),
		LoginMethod:               types.StringPointerValue(conn.LoginMethod),
		Token:                     state.Token,
		Username:                  types.StringPointerValue(conn.Username),
		BasicAuthUsername:         types.StringPointerValue(conn.BasicAuthUsername),
		BasicAuthPassword:         state.BasicAuthPassword,
		ClientCertificateEnabled:  types.BoolPointerValue(conn.ClientCertificateEnabled),
		ClientCertificate:         state.ClientCertificate,
		ClientCertificatePassword: state.ClientCertificatePassword,

		// SFTP Fields
		SecretKey:             state.SecretKey,
		SecretKeyPassphrase:   state.SecretKeyPassphrase,
		UserDirectoryIsRoot:   types.BoolPointerValue(conn.UserDirectoryIsRoot),
		WindowsServer:         types.BoolPointerValue(conn.WindowsServer),
		SSHTunnelID:           types.Int64PointerValue(conn.SSHTunnelID),
		AWSPrivatelinkEnabled: types.BoolPointerValue(conn.AWSPrivatelinkEnabled),
		// Databricks Fields
		ServerHostname:      types.StringPointerValue(conn.ServerHostname),
		HttpPath:            types.StringPointerValue(conn.HttpPath),
		AuthType:            types.StringPointerValue(conn.AuthType),
		PersonalAccessToken: state.PersonalAccessToken,
		OAuth2ClientID:      types.StringPointerValue(conn.OAuth2ClientID),
		OAuth2ClientSecret:  state.OAuth2ClientSecret,

		// MongoDB Fields
		ConnectionStringFormat:   types.StringPointerValue(conn.ConnectionStringFormat),
		ReadPreference:           types.StringPointerValue(conn.ReadPreference),
		AuthSource:               types.StringPointerValue(conn.AuthSource),
		ReplicaSet:               types.StringPointerValue(conn.ReplicaSet),
		ReadPreferenceTags:       readPreferenceTagsToList(conn.ReadPreferenceTags),
		StrictReadPreferenceTags: types.BoolPointerValue(conn.StrictReadPreferenceTags),

		// Redshift Fields
		AWSAccessKeyID:     types.StringPointerValue(conn.AWSAccessKeyID),
		AWSSecretAccessKey: state.AWSSecretAccessKey,
		SSLEnabled:         sslEnabled,

		// Oracle Fields
		TnsAdminOra:   types.StringPointerValue(conn.TnsAdminOra),
		WalletFile:    state.WalletFile,
		HasWalletFile: types.BoolPointerValue(conn.HasWalletFile),
		SSLCA:         state.SSLCA,

		// Marketo Fields
		MarketoAccountID:       types.StringPointerValue(conn.AccountID),
		MarketoClientID:        types.StringPointerValue(conn.ClientID),
		MarketoClientSecret:    state.MarketoClientSecret,
		MarketoHasClientSecret: types.BoolPointerValue(conn.HasClientSecret),
		MarketoAPIMaxCallCount: types.Int64PointerValue(conn.APIMaxCallCount),

		// START [GENERATOR:CONNECTION_STATE_READ]
		APIKey: state.APIKey,
		// END [GENERATOR:CONNECTION_STATE_READ]

		// Custom Connector Fields
		CustomConnectorID: types.Int64PointerValue(conn.CustomConnectorID),
		Scopes:            scopesToList(conn.Scopes),
		Authorized:        types.BoolPointerValue(conn.Authorized),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *connectionResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	s := &connectionResourceModel{}
	resp.Diagnostics.Append(req.State.Get(ctx, s)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteConnection(
		s.ConnectionType.ValueString(),
		s.ID.ValueInt64(),
	); err != nil {
		resp.Diagnostics.AddError(
			"Deleting connection",
			fmt.Sprintf("Unable to delete connection, got error: %s", err),
		)
		return
	}
}

func (r *connectionResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// We must write custom logic because the Read method requires two attributes to refresh.
	// For more information, see https://developer.hashicorp.com/terraform/plugin/framework/resources/import#multiple-attributes.

	idParts := strings.Split(req.ID, ",")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Importing connection",
			fmt.Sprintf("Expected import identifier with format: connection_type,connection_id. Got: %q", req.ID),
		)
		return
	}

	connectionType := idParts[0]

	connectionID, err := strconv.ParseInt(idParts[1], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Importing connection",
			fmt.Sprintf("Failed to parse connection ID: %s", err),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("connection_type"), connectionType)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), connectionID)...)
}

func (r *connectionResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	// A destroy has no plan to look at, and only a create has no prior state.
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}

	plan := &connectionResourceModel{}
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.ConnectionType.ValueString() != "salesforce" {
		return
	}

	switch plan.AuthMethod.ValueString() {
	case "oauth", "oauth_eca":
		// The API creates every Salesforce connection with user_password, so a
		// create asking for OAuth plans cleanly and then fails on apply.
		resp.Diagnostics.AddError(
			"auth_method",
			"A Salesforce connection that authenticates with OAuth can only be created on the TROCCO screen. Create it there, then bring it under Terraform with terraform import.",
		)
	}
}

func (r *connectionResource) ValidateConfig(
	ctx context.Context,
	req resource.ValidateConfigRequest,
	resp *resource.ValidateConfigResponse,
) {
	plan := &connectionResourceModel{}
	resp.Diagnostics.Append(req.Config.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	switch plan.ConnectionType.ValueString() {
	case "bigquery":
		validateBigQueryConnection(plan, resp)
	case "snowflake":
		validateRequiredString(plan.Host, "host", "Snowflake", resp)
		validateRequiredString(plan.UserName, "user_name", "Snowflake", resp)
		validateRequiredString(plan.AuthMethod, "auth_method", "Snowflake", resp)
		if plan.AuthMethod.ValueString() == "key_pair" {
			validateRequiredString(plan.PrivateKey, "private_key", "Snowflake", resp)
		}
		if plan.AuthMethod.ValueString() == "user_password" {
			validateRequiredString(plan.Password, "password", "Snowflake", resp)
		}
		validateStringAgainstPatterns(plan.Driver, "driver", "Snowflake", resp, "snowflake_jdbc_3_14_2", "snowflake_jdbc_3_17_0", "snowflake_jdbc_3_24_2", "snowflake_jdbc_4_4_1")
	case "gcs":
		validateRequiredString(plan.ApplicationName, "application_name", "GCS", resp)
		validateRequiredString(plan.ServiceAccountEmail, "service_account_email", "GCS", resp)
		validateRequiredString(plan.ProjectID, "project_id", "GCS", resp)
	case "google_spreadsheets":
		validateRequiredString(plan.ServiceAccountJSONKey, "service_account_json_key", "Google Sheets", resp)
	case "mysql":
		validateRequiredString(plan.Host, "host", "MySQL", resp)
		validateRequiredInt(plan.Port, "port", "MySQL", resp)
		validateRequiredString(plan.UserName, "user_name", "MySQL", resp)
		validateRequiredString(plan.Password, "password", "MySQL", resp)
		validateStringAgainstPatterns(plan.Driver, "driver", "MySQL", resp, "mysql_connector_java_5_1_49")
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "MySQL", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "MySQL", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "MySQL", resp)
		}
	case "salesforce":
		validateRequiredString(plan.AuthMethod, "auth_method", "Salesforce", resp)
		switch plan.AuthMethod.ValueString() {
		case "user_password":
			validateRequiredString(plan.UserName, "user_name", "Salesforce", resp)
			validateRequiredString(plan.Password, "password", "Salesforce", resp)
			validateRequiredString(plan.SecurityToken, "security_token", "Salesforce", resp)
			validateRequiredString(plan.AuthEndPoint, "auth_end_point", "Salesforce", resp)
		case "oauth", "oauth_eca":
			// The credential behind these is set up on the TROCCO screen and is
			// not part of the configuration, so there is nothing here to ask
			// for. The API reports auth_end_point as null for such a
			// connection, so a value set here would never come back and the
			// plan would never settle.
			if !plan.AuthEndPoint.IsNull() && !plan.AuthEndPoint.IsUnknown() {
				resp.Diagnostics.AddError(
					"auth_end_point",
					"auth_end_point is not accepted for a Salesforce connection that authenticates with OAuth, because the API reports it as null for such a connection.",
				)
			}
		case "":
			// Already reported as missing above.
		default:
			resp.Diagnostics.AddError(
				"auth_method",
				"auth_method must be 'user_password', 'oauth' or 'oauth_eca' for Salesforce connection.",
			)
		}
	case "s3":
		validateRequiredString(plan.AWSAuthType, "aws_auth_type", "S3", resp)
		if plan.AWSAssumeRole != nil && plan.AWSIAMUser != nil {
			resp.Diagnostics.AddError(
				"aws_auth_type",
				"`aws_assume_role` and `aws_iam_user` cannot be used together for S3 connection.",
			)
		}
		switch plan.AWSAuthType.ValueString() {
		case "iam_user":
			if plan.AWSIAMUser == nil {
				resp.Diagnostics.AddError(
					"aws_iam_user",
					"aws_iam_user is required for S3 connection with aws_auth_type `iam_user`.",
				)
			} else {
				validateRequiredString(plan.AWSIAMUser.AccessKeyID, "aws_iam_user.access_key_id", "S3", resp)
				validateRequiredString(plan.AWSIAMUser.SecretAccessKey, "aws_iam_user.secret_access_key", "S3", resp)
			}
		case "assume_role":
			if plan.AWSAssumeRole == nil {
				resp.Diagnostics.AddError(
					"aws_assume_role",
					"aws_assume_role is required for S3 connection with aws_auth_type `assume_role`.",
				)
			} else {
				validateRequiredString(plan.AWSAssumeRole.AccountID, "aws_assume_role.account_id", "S3", resp)
				validateRequiredString(plan.AWSAssumeRole.AccountRoleName, "aws_assume_role.account_role_name", "S3", resp)
			}
		}
	case "postgresql":
		validateRequiredString(plan.Host, "host", "PostgreSQL", resp)
		validateRequiredInt(plan.Port, "port", "PostgreSQL", resp)
		validateRequiredString(plan.UserName, "user_name", "PostgreSQL", resp)
		validateRequiredString(plan.Driver, "driver", "PostgreSQL", resp)
		validateStringAgainstPatterns(plan.Driver, "driver", "PostgreSQL", resp, "postgresql_42_5_1", "postgresql_42_7_4", "postgresql_9_4_1205_jdbc41")
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "PostgreSQL", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "PostgreSQL", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "PostgreSQL", resp)
		}
	case "google_analytics4":
		validateRequiredString(plan.ServiceAccountJSONKey, "service_account_json_key", "Google Analytics4", resp)
	case "google_drive":
		validateRequiredString(plan.ServiceAccountJSONKey, "service_account_json_key", "Google Drive", resp)
	case "kintone":
		validateRequiredString(plan.Domain, "domain", "Kintone", resp)
		validateRequiredString(plan.LoginMethod, "login_method", "Kintone", resp)
		validateStringAgainstPatterns(plan.LoginMethod, "login_method", "Kintone", resp, "username_and_password", "token")
		switch plan.LoginMethod.ValueString() {
		case "username_and_password":
			if plan.Password.IsNull() {
				resp.Diagnostics.AddError(
					"password",
					"password is required for Kintone connection with login_method `username_and_password`.",
				)
			}
			if plan.Username.IsNull() {
				resp.Diagnostics.AddError(
					"username",
					"username is required for Kintone connection with login_method `username_and_password`.",
				)
			}
			if !plan.Token.IsNull() {
				resp.Diagnostics.AddError(
					"token",
					"token should not be set when login_method is `username_and_password`.",
				)
			}
		case "token":
			if plan.Token.IsNull() {
				resp.Diagnostics.AddError(
					"token",
					"token is required for Kintone connection with login_method `token`.",
				)
			}
			if !plan.Password.IsNull() {
				resp.Diagnostics.AddError(
					"password",
					"password should not be set when login_method is `token`.",
				)
			}
		}
		validateKintoneClientCertificate(plan, resp)
	case "sftp":
		validateRequiredString(plan.Host, "host", "SFTP", resp)
		validateRequiredInt(plan.Port, "port", "SFTP", resp)
		validateRequiredString(plan.UserName, "user_name", "SFTP", resp)
		if plan.AWSPrivatelinkEnabled.ValueBool() {
			validateRequiredInt(plan.SSHTunnelID, "ssh_tunnel_id", "SFTP", resp)
		}
	case "databricks":
		validateRequiredString(plan.ServerHostname, "server_hostname", "Databricks", resp)
		validateRequiredString(plan.HttpPath, "http_path", "Databricks", resp)
		validateRequiredString(plan.AuthType, "auth_type", "Databricks", resp)
		validateStringAgainstPatterns(plan.AuthType, "auth_type", "Databricks", resp, "pat", "oauth-m2m")
		switch plan.AuthType.ValueString() {
		case "pat":
			if plan.PersonalAccessToken.IsNull() {
				resp.Diagnostics.AddError(
					"personal_access_token",
					"personal_access_token is required for Databricks connection with auth_type `pat`.",
				)
			}
		case "oauth-m2m":
			if plan.OAuth2ClientID.IsNull() {
				resp.Diagnostics.AddError(
					"oauth2_client_id",
					"oauth2_client_id is required for Databricks connection with auth_type `oauth-m2m`.",
				)
			}
			if plan.OAuth2ClientSecret.IsNull() {
				resp.Diagnostics.AddError(
					"oauth2_client_secret",
					"oauth2_client_secret is required for Databricks connection with auth_type `oauth-m2m`.",
				)
			}
		}
	case "mongodb":
		validateRequiredString(plan.Host, "host", "MongoDB", resp)
		validateRequiredInt(plan.Port, "port", "MongoDB", resp)
		if !plan.AuthMethod.IsNull() {
			validateStringAgainstPatterns(plan.AuthMethod, "auth_method", "MongoDB", resp, "auto", "mongodb-cr", "scram-sha-1")
		}
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "MongoDB", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "MongoDB", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "MongoDB", resp)
		}
	case "redshift":
		validateRequiredString(plan.Host, "host", "Redshift", resp)
		validateRequiredInt(plan.Port, "port", "Redshift", resp)
		validateRequiredString(plan.UserName, "user_name", "Redshift", resp)
		validateRequiredString(plan.Password, "password", "Redshift", resp)
		validateRequiredString(plan.AWSAccessKeyID, "aws_access_key_id", "Redshift", resp)
		validateRequiredString(plan.AWSSecretAccessKey, "aws_secret_access_key", "Redshift", resp)
		if plan.AWSPrivatelinkEnabled.ValueBool() {
			validateRequiredInt(plan.SSHTunnelID, "ssh_tunnel_id", "Redshift", resp)
		}
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "Redshift", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "Redshift", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "Redshift", resp)
		}
	case "oracle":
		validateRequiredString(plan.UserName, "user_name", "Oracle", resp)
		validateRequiredString(plan.Password, "password", "Oracle", resp)
		validateRequiredString(plan.Driver, "driver", "Oracle", resp)
		validateStringAgainstPatterns(plan.Driver, "driver", "Oracle", resp, "12c-ojdbc7.jar", "19c-ojdbc8.jar", "26ai-ojdbc8.jar")
		// host/port and tns_admin_ora are mutually exclusive: exactly one of them must be specified.
		hasHostPort := !plan.Host.IsNull() && !plan.Port.IsNull()
		hasHostOrPort := !plan.Host.IsNull() || !plan.Port.IsNull()
		hasTnsAdmin := !plan.TnsAdminOra.IsNull()
		switch {
		case !hasHostPort && !hasTnsAdmin:
			resp.Diagnostics.AddError(
				"oracle_connection",
				"either host and port, or tns_admin_ora must be specified for Oracle connection.",
			)
		case hasHostOrPort && hasTnsAdmin:
			resp.Diagnostics.AddError(
				"oracle_connection",
				"host/port and tns_admin_ora cannot be specified at the same time for Oracle connection.",
			)
		}
		if plan.AWSPrivatelinkEnabled.ValueBool() {
			validateRequiredInt(plan.SSHTunnelID, "ssh_tunnel_id", "Oracle", resp)
		}
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "Oracle", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "Oracle", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "Oracle", resp)
		}
	case "sqlserver":
		validateRequiredString(plan.Host, "host", "SQL Server", resp)
		validateRequiredInt(plan.Port, "port", "SQL Server", resp)
		validateRequiredString(plan.UserName, "user_name", "SQL Server", resp)
		validateRequiredString(plan.Password, "password", "SQL Server", resp)
		validateRequiredString(plan.Driver, "driver", "SQL Server", resp)
		validateStringAgainstPatterns(plan.Driver, "driver", "SQL Server", resp, "ms_sqlserver_jdbc_driver_8_2", "ms_sqlserver_jdbc_driver_12_6", "ms_sqlserver_jdbc_driver_13_4", "jtds_driver_1_3_1")
		if plan.SSL != nil {
			resp.Diagnostics.AddError(
				"ssl",
				"ssl is not supported for SQL Server connection. Use ssl_enabled instead.",
			)
		}
		if plan.Gateway != nil {
			validateRequiredString(plan.Gateway.Host, "gateway.host", "SQL Server", resp)
			validateRequiredInt(plan.Gateway.Port, "gateway.port", "SQL Server", resp)
			validateRequiredString(plan.Gateway.UserName, "gateway.user_name", "SQL Server", resp)
		}
	case "marketo":
		validateRequiredString(plan.MarketoAccountID, "account_id", "Marketo", resp)
		validateRequiredString(plan.MarketoClientID, "client_id", "Marketo", resp)
		validateRequiredString(plan.MarketoClientSecret, "client_secret", "Marketo", resp)
	case "custom_connector":
		validateRequiredInt(plan.CustomConnectorID, "custom_connector_id", "Custom Connector", resp)
	}
}

func validateBigQueryConnection(plan *connectionResourceModel, resp *resource.ValidateConfigResponse) {
	isWif := !plan.IsWorkloadIdentityFederation.IsNull() && plan.IsWorkloadIdentityFederation.ValueBool()
	isServiceAccount := !plan.ServiceAccountJSONKey.IsNull()
	isWifConfig := !plan.WorkloadIdentityFederationConfig.IsNull()

	// Check exclusive parameters
	if isServiceAccount && isWifConfig {
		resp.Diagnostics.AddError(
			"bigquery_connection",
			"service_account_json_key and workload_identity_federation_config cannot be used together for BigQuery connection.",
		)
	}

	// Validate based on authentication method
	if isWif {
		// WIF authentication
		if !isWifConfig {
			resp.Diagnostics.AddError(
				"workload_identity_federation_config",
				"workload_identity_federation_config is required when is_workload_identity_federation is true.",
			)
		} else {
			// Validate WIF config JSON and audience key
			validateWifConfig(plan.WorkloadIdentityFederationConfig, resp)
		}
		if plan.ProjectID.IsNull() {
			resp.Diagnostics.AddError(
				"project_id",
				"project_id is required when is_workload_identity_federation is true.",
			)
		}
	} else if !isServiceAccount {
		// Service Account authentication
		resp.Diagnostics.AddError(
			"service_account_json_key",
			"service_account_json_key is required when is_workload_identity_federation is false or not specified.",
		)
	}
}

func validateWifConfig(configStr types.String, resp *resource.ValidateConfigResponse) {
	if configStr.IsNull() || configStr.IsUnknown() {
		return
	}

	jsonStr := configStr.ValueString()

	// Parse JSON
	var config map[string]interface{}
	decoder := json.NewDecoder(strings.NewReader(jsonStr))
	if err := decoder.Decode(&config); err != nil {
		resp.Diagnostics.AddError(
			"workload_identity_federation_config",
			fmt.Sprintf("workload_identity_federation_config must be valid JSON: %s", err.Error()),
		)
		return
	}

	// Check for required audience key
	if _, ok := config["audience"]; !ok {
		resp.Diagnostics.AddError(
			"workload_identity_federation_config",
			"audience key is required in workload_identity_federation_config.",
		)
	}
}

func validateStringAgainstPatterns(field types.String, fieldName, connectionType string, resp *resource.ValidateConfigResponse, patterns ...string) {
	if field.IsNull() {
		return
	}

	for _, pattern := range patterns {
		if field.ValueString() == pattern {
			return
		}
	}

	resp.Diagnostics.AddError(
		fieldName,
		fmt.Sprintf("%s: `%s` is invalid for %s connection. Valid values are: %s",
			fieldName,
			field.ValueString(),
			connectionType,
			strings.Join(patterns, ", "),
		),
	)
}

// validateKintoneClientCertificate rejects client_certificate_password without client_certificate.
func validateKintoneClientCertificate(plan *connectionResourceModel, resp *resource.ValidateConfigResponse) {
	if !plan.ClientCertificatePassword.IsNull() && plan.ClientCertificate.IsNull() {
		resp.Diagnostics.AddError(
			"client_certificate_password",
			"client_certificate is required for Kintone connection when client_certificate_password is set.",
		)
	}
}

func validateRequiredString(field types.String, fieldName, connectionType string, resp *resource.ValidateConfigResponse) {
	if field.IsNull() {
		resp.Diagnostics.AddError(
			fieldName,
			fmt.Sprintf("%s is required for %s connection.", fieldName, connectionType),
		)
	}
}

func validateRequiredInt(field types.Int64, fieldName, connectionType string, resp *resource.ValidateConfigResponse) {
	if field.IsNull() {
		resp.Diagnostics.AddError(
			fieldName,
			fmt.Sprintf("%s is required for %s connection.", fieldName, connectionType),
		)
	}
}

var readPreferenceTagObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	},
}

var readPreferenceTagsListType = types.ListType{
	ElemType: readPreferenceTagObjectType,
}

func readPreferenceTagsToList(tags *[][]client.ReadPreferenceTag) types.List {
	if tags == nil {
		return types.ListNull(readPreferenceTagsListType)
	}

	outerElements := make([]attr.Value, len(*tags))
	for i, innerTags := range *tags {
		innerElements := make([]attr.Value, len(innerTags))
		for j, tag := range innerTags {
			obj, _ := types.ObjectValue(
				readPreferenceTagObjectType.AttrTypes,
				map[string]attr.Value{
					"key":   types.StringValue(tag.Key),
					"value": types.StringValue(tag.Value),
				},
			)
			innerElements[j] = obj
		}
		innerList, _ := types.ListValue(readPreferenceTagObjectType, innerElements)
		outerElements[i] = innerList
	}
	result, _ := types.ListValue(readPreferenceTagsListType, outerElements)
	return result
}

func readPreferenceTagsFromList(list types.List) [][]client.ReadPreferenceTag {
	outerElements := list.Elements()
	result := make([][]client.ReadPreferenceTag, len(outerElements))
	for i, outerElem := range outerElements {
		innerList, ok := outerElem.(types.List)
		if !ok {
			panic("unexpected type for read_preference_tags outer element")
		}
		innerElements := innerList.Elements()
		result[i] = make([]client.ReadPreferenceTag, len(innerElements))
		for j, innerElem := range innerElements {
			obj, ok := innerElem.(types.Object)
			if !ok {
				panic("unexpected type for read_preference_tags inner element")
			}
			attrs := obj.Attributes()
			key, ok := attrs["key"].(types.String)
			if !ok {
				panic("unexpected type for read_preference_tags key")
			}
			value, ok := attrs["value"].(types.String)
			if !ok {
				panic("unexpected type for read_preference_tags value")
			}
			result[i][j] = client.ReadPreferenceTag{
				Key:   key.ValueString(),
				Value: value.ValueString(),
			}
		}
	}
	return result
}

func scopesToList(scopes *[]string) types.List {
	if scopes == nil {
		return types.ListNull(types.StringType)
	}

	elements := make([]attr.Value, len(*scopes))
	for i, scope := range *scopes {
		elements[i] = types.StringValue(scope)
	}
	result, _ := types.ListValue(types.StringType, elements)
	return result
}

// scopesFromList converts the `scopes` list into its wire shape.
//
// The type assertion cannot fail: the schema declares the attribute as
// `ElementType: types.StringType`, so a non-string element would mean the
// provider's own schema and model disagree. It panics rather than dropping the
// element, since silently sending an incomplete scope list would replace the
// stored scopes with the wrong set. The callers
// (ToCreateConnectionInput/ToUpdateConnectionInput) have no diagnostics channel
// to report this through, which is why readPreferenceTagsFromList above asserts
// the same way.
func scopesFromList(list types.List) []string {
	elements := list.Elements()
	result := make([]string, len(elements))
	for i, elem := range elements {
		s, ok := elem.(types.String)
		if !ok {
			panic("unexpected type for scopes element")
		}
		result[i] = s.ValueString()
	}
	return result
}

// parseWifConfig parses JSON string to map for workload identity federation config.
func parseWifConfig(configStr *string) interface{} {
	if configStr == nil || *configStr == "" {
		return nil
	}

	var config interface{}
	if err := json.Unmarshal([]byte(*configStr), &config); err != nil {
		// If parsing fails, return original string.
		return *configStr
	}
	return config
}
