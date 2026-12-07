package job_definitions

import (
	"context"
	"terraform-provider-trocco/internal/client"
	"terraform-provider-trocco/internal/provider/model"
	inputOptionModel "terraform-provider-trocco/internal/provider/model/job_definition/input_option"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type InputOption struct {
	MySQLInputOption               *inputOptionModel.MySQLInputOption               `tfsdk:"mysql_input_option"`
	GcsInputOption                 *inputOptionModel.GcsInputOption                 `tfsdk:"gcs_input_option"`
	SnowflakeInputOption           *inputOptionModel.SnowflakeInputOption           `tfsdk:"snowflake_input_option"`
	SalesforceInputOption          *inputOptionModel.SalesforceInputOption          `tfsdk:"salesforce_input_option"`
	GoogleSpreadsheetsInputOption  *inputOptionModel.GoogleSpreadsheetsInputOption  `tfsdk:"google_spreadsheets_input_option"`
	S3InputOption                  *inputOptionModel.S3InputOption                  `tfsdk:"s3_input_option"`
	BigqueryInputOption            *inputOptionModel.BigqueryInputOption            `tfsdk:"bigquery_input_option"`
	PostgreSQLInputOption          *inputOptionModel.PostgreSQLInputOption          `tfsdk:"postgresql_input_option"`
	SQLServerInputOption           *inputOptionModel.SQLServerInputOption           `tfsdk:"sqlserver_input_option"`
	GoogleAnalytics4InputOption    *inputOptionModel.GoogleAnalytics4InputOption    `tfsdk:"google_analytics4_input_option"`
	HttpInputOption                *inputOptionModel.HttpInputOption                `tfsdk:"http_input_option"`
	KintoneInputOption             *inputOptionModel.KintoneInputOption             `tfsdk:"kintone_input_option"`
	YahooAdsApiYssInputOption      *inputOptionModel.YahooAdsApiYssInputOption      `tfsdk:"yahoo_ads_api_yss_input_option"`
	YahooAdsApiYdnInputOption      *inputOptionModel.YahooAdsApiYdnInputOption      `tfsdk:"yahoo_ads_api_ydn_input_option"`
	SftpInputOption                *inputOptionModel.SftpInputOption                `tfsdk:"sftp_input_option"`
	HubspotInputOption             *inputOptionModel.HubspotInputOption             `tfsdk:"hubspot_input_option"`
	DatabricksInputOption          *inputOptionModel.DatabricksInputOption          `tfsdk:"databricks_input_option"`
	MongoDBInputOption             *inputOptionModel.MongoDBInputOption             `tfsdk:"mongodb_input_option"`
	GoogleAdsInputOption           *inputOptionModel.GoogleAdsInputOption           `tfsdk:"google_ads_input_option"`
	GoogleDriveInputOption         *inputOptionModel.GoogleDriveInputOption         `tfsdk:"google_drive_input_option"`
	RedshiftInputOption            *inputOptionModel.RedshiftInputOption            `tfsdk:"redshift_input_option"`
	OracleInputOption              *inputOptionModel.OracleInputOption              `tfsdk:"oracle_input_option"`
	FacebookAdsInsightsInputOption *inputOptionModel.FacebookAdsInsightsInputOption `tfsdk:"facebook_ads_insights_input_option"`
	MarketoInputOption             *inputOptionModel.MarketoInputOption             `tfsdk:"marketo_input_option"`
	CustomConnectorInputOption     *inputOptionModel.CustomConnectorInputOption     `tfsdk:"custom_connector_input_option"`
	// START [GENERATOR:INPUT_OPTION_STRUCT_FIELD]
	// pagerduty (auto-generated)
	PagerdutyInputOption *inputOptionModel.PagerdutyInputOption `tfsdk:"pagerduty_input_option"`
	// END [GENERATOR:INPUT_OPTION_STRUCT_FIELD]
}

func NewInputOption(ctx context.Context, inputOption client.InputOption, previous *InputOption) (*InputOption, diag.Diagnostics) {
	var previousHttpInputOption *inputOptionModel.HttpInputOption
	if previous != nil {
		previousHttpInputOption = previous.HttpInputOption
	}
	httpInputOption, diags := inputOptionModel.NewHttpInputOption(ctx, inputOption.HttpInputOption, previousHttpInputOption)
	customConnectorInputOption, d := inputOptionModel.NewCustomConnectorInputOption(ctx, inputOption.CustomConnectorInputOption)
	diags.Append(d...)

	var previousPostgreSQLInputOption *inputOptionModel.PostgreSQLInputOption
	var previousSQLServerInputOption *inputOptionModel.SQLServerInputOption
	if previous != nil {
		previousPostgreSQLInputOption = previous.PostgreSQLInputOption
		previousSQLServerInputOption = previous.SQLServerInputOption
	}

	return &InputOption{
		GcsInputOption:                 inputOptionModel.NewGcsInputOption(ctx, inputOption.GcsInputOption),
		MySQLInputOption:               inputOptionModel.NewMysqlInputOption(ctx, inputOption.MySQLInputOption),
		SnowflakeInputOption:           inputOptionModel.NewSnowflakeInputOption(ctx, inputOption.SnowflakeInputOption),
		SalesforceInputOption:          inputOptionModel.NewSalesforceInputOption(ctx, inputOption.SalesforceInputOption),
		GoogleSpreadsheetsInputOption:  inputOptionModel.NewGoogleSpreadsheetsInputOption(ctx, inputOption.GoogleSpreadsheetsInputOption),
		S3InputOption:                  inputOptionModel.NewS3InputOption(ctx, inputOption.S3InputOption),
		BigqueryInputOption:            inputOptionModel.NewBigqueryInputOption(ctx, inputOption.BigqueryInputOption),
		PostgreSQLInputOption:          inputOptionModel.NewPostgreSQLInputOption(ctx, inputOption.PostgreSQLInputOption, previousPostgreSQLInputOption),
		SQLServerInputOption:           inputOptionModel.NewSQLServerInputOption(ctx, inputOption.SQLServerInputOption, previousSQLServerInputOption),
		GoogleAnalytics4InputOption:    inputOptionModel.NewGoogleAnalytics4InputOption(ctx, inputOption.GoogleAnalytics4InputOption),
		HttpInputOption:                httpInputOption,
		KintoneInputOption:             inputOptionModel.NewKintoneInputOption(ctx, inputOption.KintoneInputOption),
		YahooAdsApiYssInputOption:      inputOptionModel.NewYahooAdsApiYssInputOption(ctx, inputOption.YahooAdsApiYssInputOption),
		YahooAdsApiYdnInputOption:      inputOptionModel.NewYahooAdsApiYdnInputOption(ctx, inputOption.YahooAdsApiYdnInputOption),
		SftpInputOption:                inputOptionModel.NewSftpInputOption(ctx, inputOption.SftpInputOption),
		HubspotInputOption:             inputOptionModel.NewHubspotInputOption(ctx, inputOption.HubspotInputOption),
		DatabricksInputOption:          inputOptionModel.NewDatabricksInputOption(ctx, inputOption.DatabricksInputOption),
		MongoDBInputOption:             inputOptionModel.NewMongodbInputOption(ctx, inputOption.MongoDBInputOption),
		GoogleAdsInputOption:           inputOptionModel.NewGoogleAdsInputOption(ctx, inputOption.GoogleAdsInputOption),
		GoogleDriveInputOption:         inputOptionModel.NewGoogleDriveInputOption(ctx, inputOption.GoogleDriveInputOption),
		RedshiftInputOption:            inputOptionModel.NewRedshiftInputOption(ctx, inputOption.RedshiftInputOption),
		OracleInputOption:              inputOptionModel.NewOracleInputOption(ctx, inputOption.OracleInputOption),
		FacebookAdsInsightsInputOption: inputOptionModel.NewFacebookAdsInsightsInputOption(ctx, inputOption.FacebookAdsInsightsInputOption),
		MarketoInputOption:             inputOptionModel.NewMarketoInputOption(ctx, inputOption.MarketoInputOption),
		CustomConnectorInputOption:     customConnectorInputOption,
		// START [GENERATOR:INPUT_OPTION_NEW]
		// pagerduty (auto-generated)
		PagerdutyInputOption: inputOptionModel.NewPagerdutyInputOption(ctx, inputOption.PagerdutyInputOption),
		// END [GENERATOR:INPUT_OPTION_NEW]
	}, diags
}

func (o InputOption) ToInput(ctx context.Context) (client.InputOptionInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	httpInput, d := o.HttpInputOption.ToInput(ctx)
	diags.Append(d...)

	customConnectorInput, d := o.CustomConnectorInputOption.ToInput(ctx)
	diags.Append(d...)

	return client.InputOptionInput{
		GcsInputOption:                 model.WrapObject(o.GcsInputOption.ToInput(ctx)),
		MySQLInputOption:               model.WrapObject(o.MySQLInputOption.ToInput(ctx)),
		SnowflakeInputOption:           model.WrapObject(o.SnowflakeInputOption.ToInput(ctx)),
		SalesforceInputOption:          model.WrapObject(o.SalesforceInputOption.ToInput(ctx)),
		GoogleSpreadsheetsInputOption:  model.WrapObject(o.GoogleSpreadsheetsInputOption.ToInput(ctx)),
		S3InputOption:                  model.WrapObject(o.S3InputOption.ToInput(ctx)),
		BigqueryInputOption:            model.WrapObject(o.BigqueryInputOption.ToInput(ctx)),
		PostgreSQLInputOption:          model.WrapObject(o.PostgreSQLInputOption.ToInput(ctx)),
		SQLServerInputOption:           model.WrapObject(o.SQLServerInputOption.ToInput(ctx)),
		GoogleAnalytics4InputOption:    model.WrapObject(o.GoogleAnalytics4InputOption.ToInput(ctx)),
		HttpInputOption:                model.WrapObject(httpInput),
		KintoneInputOption:             model.WrapObject(o.KintoneInputOption.ToInput(ctx)),
		YahooAdsApiYssInputOption:      model.WrapObject(o.YahooAdsApiYssInputOption.ToInput(ctx)),
		YahooAdsApiYdnInputOption:      model.WrapObject(o.YahooAdsApiYdnInputOption.ToInput(ctx)),
		SftpInputOption:                model.WrapObject(o.SftpInputOption.ToInput(ctx)),
		HubspotInputOption:             model.WrapObject(o.HubspotInputOption.ToInput(ctx)),
		DatabricksInputOption:          model.WrapObject(o.DatabricksInputOption.ToInput(ctx)),
		MongoDBInputOption:             model.WrapObject(o.MongoDBInputOption.ToInput(ctx)),
		GoogleAdsInputOption:           model.WrapObject(o.GoogleAdsInputOption.ToInput(ctx)),
		GoogleDriveInputOption:         model.WrapObject(o.GoogleDriveInputOption.ToInput(ctx)),
		RedshiftInputOption:            model.WrapObject(o.RedshiftInputOption.ToInput(ctx)),
		OracleInputOption:              model.WrapObject(o.OracleInputOption.ToInput(ctx)),
		FacebookAdsInsightsInputOption: model.WrapObject(o.FacebookAdsInsightsInputOption.ToInput(ctx)),
		MarketoInputOption:             model.WrapObject(o.MarketoInputOption.ToInput(ctx)),
		CustomConnectorInputOption:     model.WrapObject(customConnectorInput),
		// START [GENERATOR:INPUT_OPTION_TO_INPUT]
		// pagerduty (auto-generated)
		PagerdutyInputOption: model.WrapObject(o.PagerdutyInputOption.ToInput(ctx)),
		// END [GENERATOR:INPUT_OPTION_TO_INPUT]
	}, diags
}

func (o InputOption) ToUpdateInput(ctx context.Context) (*client.UpdateInputOptionInput, diag.Diagnostics) {
	var diags diag.Diagnostics
	httpInput, d := o.HttpInputOption.ToUpdateInput(ctx)
	diags.Append(d...)

	customConnectorInput, d := o.CustomConnectorInputOption.ToUpdateInput(ctx)
	diags.Append(d...)

	return &client.UpdateInputOptionInput{
		GcsInputOption:                 model.WrapObject(o.GcsInputOption.ToUpdateInput(ctx)),
		MySQLInputOption:               model.WrapObject(o.MySQLInputOption.ToUpdateInput(ctx)),
		SnowflakeInputOption:           model.WrapObject(o.SnowflakeInputOption.ToUpdateInput(ctx)),
		SalesforceInputOption:          model.WrapObject(o.SalesforceInputOption.ToUpdateInput(ctx)),
		GoogleSpreadsheetsInputOption:  model.WrapObject(o.GoogleSpreadsheetsInputOption.ToUpdateInput(ctx)),
		S3InputOption:                  model.WrapObject(o.S3InputOption.ToUpdateInput(ctx)),
		BigqueryInputOption:            model.WrapObject(o.BigqueryInputOption.ToUpdateInput(ctx)),
		PostgreSQLInputOption:          model.WrapObject(o.PostgreSQLInputOption.ToUpdateInput(ctx)),
		SQLServerInputOption:           model.WrapObject(o.SQLServerInputOption.ToUpdateInput(ctx)),
		GoogleAnalytics4InputOption:    model.WrapObject(o.GoogleAnalytics4InputOption.ToUpdateInput(ctx)),
		HttpInputOption:                model.WrapObject(httpInput),
		KintoneInputOption:             model.WrapObject(o.KintoneInputOption.ToUpdateInput(ctx)),
		YahooAdsApiYssInputOption:      model.WrapObject(o.YahooAdsApiYssInputOption.ToUpdateInput(ctx)),
		YahooAdsApiYdnInputOption:      model.WrapObject(o.YahooAdsApiYdnInputOption.ToUpdateInput(ctx)),
		SftpInputOption:                model.WrapObject(o.SftpInputOption.ToUpdateInput(ctx)),
		HubspotInputOption:             model.WrapObject(o.HubspotInputOption.ToUpdateInput(ctx)),
		DatabricksInputOption:          model.WrapObject(o.DatabricksInputOption.ToUpdateInput(ctx)),
		MongoDBInputOption:             model.WrapObject(o.MongoDBInputOption.ToUpdateInput(ctx)),
		GoogleAdsInputOption:           model.WrapObject(o.GoogleAdsInputOption.ToUpdateInput(ctx)),
		GoogleDriveInputOption:         model.WrapObject(o.GoogleDriveInputOption.ToUpdateInput(ctx)),
		RedshiftInputOption:            model.WrapObject(o.RedshiftInputOption.ToUpdateInput(ctx)),
		OracleInputOption:              model.WrapObject(o.OracleInputOption.ToUpdateInput(ctx)),
		FacebookAdsInsightsInputOption: model.WrapObject(o.FacebookAdsInsightsInputOption.ToUpdateInput(ctx)),
		MarketoInputOption:             model.WrapObject(o.MarketoInputOption.ToUpdateInput(ctx)),
		CustomConnectorInputOption:     model.WrapObject(customConnectorInput),
		// START [GENERATOR:INPUT_OPTION_TO_UPDATE_INPUT]
		// pagerduty (auto-generated)
		PagerdutyInputOption: model.WrapObject(o.PagerdutyInputOption.ToUpdateInput(ctx)),
		// END [GENERATOR:INPUT_OPTION_TO_UPDATE_INPUT]
	}, diags
}
