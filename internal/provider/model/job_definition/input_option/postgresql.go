package input_options

import (
	"context"
	"fmt"
	inputOptionEntities "terraform-provider-trocco/internal/client/entity/job_definition/input_option"
	inputOptionParameters "terraform-provider-trocco/internal/client/parameter/job_definition/input_option"
	"terraform-provider-trocco/internal/provider/model"
	"terraform-provider-trocco/internal/provider/model/job_definition/common"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type PostgreSQLInputOption struct {
	PostgreSQLConnectionID    types.Int64  `tfsdk:"postgresql_connection_id"`
	Database                  types.String `tfsdk:"database"`
	Schema                    types.String `tfsdk:"schema"`
	Query                     types.String `tfsdk:"query"`
	IncrementalLoadingEnabled types.Bool   `tfsdk:"incremental_loading_enabled"`
	Table                     types.String `tfsdk:"table"`
	IncrementalColumns        types.String `tfsdk:"incremental_columns"`
	LastRecord                types.String `tfsdk:"last_record"`
	FetchRows                 types.Int64  `tfsdk:"fetch_rows"`
	ConnectTimeout            types.Int64  `tfsdk:"connect_timeout"`
	SocketTimeout             types.Int64  `tfsdk:"socket_timeout"`
	DefaultTimeZone           types.String `tfsdk:"default_time_zone"`
	SourceTimeZone            types.String `tfsdk:"source_time_zone"`
	InputOptionColumns        types.List   `tfsdk:"input_option_columns"`
	CustomVariableSettings    types.List   `tfsdk:"custom_variable_settings"`
	InputOptionColumnOptions  types.List   `tfsdk:"input_option_column_options"`
}

type InputOptionColumnOptions struct {
	ColumnName      types.String `tfsdk:"column_name"`
	ColumnValueType types.String `tfsdk:"column_value_type"`
}

func (InputOptionColumnOptions) attrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"column_name":       types.StringType,
		"column_value_type": types.StringType,
	}
}

type PostgreSQLInputOptionColumn struct {
	Name types.String `tfsdk:"name"`
	Type types.String `tfsdk:"type"`
}

func (PostgreSQLInputOptionColumn) attrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name": types.StringType,
		"type": types.StringType,
	}
}

func NewPostgreSQLInputOption(ctx context.Context, postgresqlInputOption *inputOptionEntities.PostgreSQLInputOption, previous *PostgreSQLInputOption) *PostgreSQLInputOption {
	if postgresqlInputOption == nil {
		return nil
	}

	// default_time_zone is deprecated and has no effect on the transfer. The provider
	// no longer sends it (ToInput/ToUpdateInput) or reads it from the API response, so
	// its value is carried forward from the prior state/plan to avoid a plan diff on
	// existing configs that still set it (mirrors how write-only/API-omitted values
	// are handled elsewhere, e.g. HttpInputOption).
	defaultTimeZone := types.StringNull()
	if previous != nil {
		defaultTimeZone = previous.DefaultTimeZone
	}

	result := &PostgreSQLInputOption{
		Database:                  types.StringValue(postgresqlInputOption.Database),
		Schema:                    types.StringValue(postgresqlInputOption.Schema),
		Table:                     types.StringPointerValue(postgresqlInputOption.Table),
		Query:                     types.StringPointerValue(postgresqlInputOption.Query),
		IncrementalColumns:        types.StringPointerValue(postgresqlInputOption.IncrementalColumns),
		LastRecord:                types.StringPointerValue(postgresqlInputOption.LastRecord),
		IncrementalLoadingEnabled: types.BoolValue(postgresqlInputOption.IncrementalLoadingEnabled),
		FetchRows:                 types.Int64Value(postgresqlInputOption.FetchRows),
		ConnectTimeout:            types.Int64Value(postgresqlInputOption.ConnectTimeout),
		SocketTimeout:             types.Int64Value(postgresqlInputOption.SocketTimeout),
		DefaultTimeZone:           defaultTimeZone,
		SourceTimeZone:            types.StringPointerValue(postgresqlInputOption.SourceTimeZone),
		PostgreSQLConnectionID:    types.Int64Value(postgresqlInputOption.PostgreSQLConnectionID),
	}

	inputOptionColumns, err := newPostgresqlInputOptionColumns(ctx, postgresqlInputOption.InputOptionColumns)
	if err != nil {
		return nil
	}
	result.InputOptionColumns = inputOptionColumns

	inputOptionColumnOptions, err := newInputOptionColumnOptions(ctx, postgresqlInputOption.InputOptionColumnOptions)
	if err != nil {
		return nil
	}
	result.InputOptionColumnOptions = inputOptionColumnOptions

	customVariableSettings, err := common.ConvertCustomVariableSettingsToList(ctx, postgresqlInputOption.CustomVariableSettings)
	if err != nil {
		return nil
	}
	result.CustomVariableSettings = customVariableSettings

	return result
}

func newPostgresqlInputOptionColumns(
	ctx context.Context,
	inputOptionColumns []inputOptionEntities.PostgreSQLInputOptionColumn,
) (types.List, error) {
	objectType := types.ObjectType{
		AttrTypes: PostgreSQLInputOptionColumn{}.attrTypes(),
	}

	if inputOptionColumns == nil {
		return types.ListNull(objectType), nil
	}

	columns := make([]PostgreSQLInputOptionColumn, 0, len(inputOptionColumns))
	for _, input := range inputOptionColumns {
		column := PostgreSQLInputOptionColumn{
			Name: types.StringValue(input.Name),
			Type: types.StringValue(input.Type),
		}
		columns = append(columns, column)
	}

	listValue, diags := types.ListValueFrom(ctx, objectType, columns)
	if diags.HasError() {
		return types.ListNull(objectType), fmt.Errorf("failed to convert input option columns to ListValue: %v", diags)
	}
	return listValue, nil
}

func newInputOptionColumnOptions(ctx context.Context, inputOptions []inputOptionEntities.InputOptionColumnOptions) (types.List, error) {

	objectType := types.ObjectType{
		AttrTypes: InputOptionColumnOptions{}.attrTypes(),
	}

	if inputOptions == nil {
		return types.ListNull(objectType), nil
	}

	options := make([]InputOptionColumnOptions, 0, len(inputOptions))
	for _, input := range inputOptions {
		option := InputOptionColumnOptions{
			ColumnName:      types.StringValue(input.ColumnName),
			ColumnValueType: types.StringValue(input.ColumnValueType),
		}
		options = append(options, option)
	}

	setValue, diags := types.ListValueFrom(ctx, objectType, options)
	if diags.HasError() {
		return types.ListNull(objectType), fmt.Errorf("failed to convert input option column options to ListValue: %v", diags)
	}
	return setValue, nil
}

func (postgresqlInputOption *PostgreSQLInputOption) ToInput(ctx context.Context) *inputOptionParameters.PostgreSQLInputOptionInput {
	if postgresqlInputOption == nil {
		return nil
	}

	var columnOptionValues []PostgreSQLInputOptionColumn
	if !postgresqlInputOption.InputOptionColumns.IsNull() && !postgresqlInputOption.InputOptionColumns.IsUnknown() {
		diags := postgresqlInputOption.InputOptionColumns.ElementsAs(ctx, &columnOptionValues, false)
		if diags.HasError() {
			return nil
		}
	}

	var columnOptions []InputOptionColumnOptions
	if !postgresqlInputOption.InputOptionColumnOptions.IsNull() && !postgresqlInputOption.InputOptionColumnOptions.IsUnknown() {
		diags := postgresqlInputOption.InputOptionColumnOptions.ElementsAs(ctx, &columnOptions, false)
		if diags.HasError() {
			return nil
		}
	}

	customVarSettings := common.ExtractCustomVariableSettings(ctx, postgresqlInputOption.CustomVariableSettings)

	return &inputOptionParameters.PostgreSQLInputOptionInput{
		Database:                  postgresqlInputOption.Database.ValueString(),
		Schema:                    model.NewNullableString(postgresqlInputOption.Schema),
		Table:                     model.NewNullableString(postgresqlInputOption.Table),
		Query:                     model.NewNullableString(postgresqlInputOption.Query),
		IncrementalColumns:        model.NewNullableString(postgresqlInputOption.IncrementalColumns),
		LastRecord:                model.NewNullableString(postgresqlInputOption.LastRecord),
		IncrementalLoadingEnabled: model.NewNullableBool(postgresqlInputOption.IncrementalLoadingEnabled),
		FetchRows:                 model.NewNullableInt64(postgresqlInputOption.FetchRows),
		ConnectTimeout:            model.NewNullableInt64(postgresqlInputOption.ConnectTimeout),
		SocketTimeout:             model.NewNullableInt64(postgresqlInputOption.SocketTimeout),
		SourceTimeZone:            model.NewNullableString(postgresqlInputOption.SourceTimeZone),
		PostgreSQLConnectionID:    postgresqlInputOption.PostgreSQLConnectionID.ValueInt64(),
		InputOptionColumns:        toPostgresqlInputOptionColumnsInput(columnOptionValues),
		InputOptionColumnOptions:  model.WrapObjectList(toInputOptionColumnOptions(columnOptions)),
		CustomVariableSettings:    model.ToCustomVariableSettingInputs(customVarSettings),
	}
}

func (postgresqlInputOption *PostgreSQLInputOption) ToUpdateInput(ctx context.Context) *inputOptionParameters.UpdatePostgreSQLInputOptionInput {
	if postgresqlInputOption == nil {
		return nil
	}

	var columnOptionValues []PostgreSQLInputOptionColumn
	if !postgresqlInputOption.InputOptionColumns.IsNull() {
		if !postgresqlInputOption.InputOptionColumns.IsUnknown() {
			diags := postgresqlInputOption.InputOptionColumns.ElementsAs(ctx, &columnOptionValues, false)
			if diags.HasError() {
				return nil
			}
		} else {
			columnOptionValues = []PostgreSQLInputOptionColumn{}
		}
	} else {
		columnOptionValues = []PostgreSQLInputOptionColumn{}
	}

	var columnOptions []InputOptionColumnOptions
	if !postgresqlInputOption.InputOptionColumnOptions.IsNull() {
		if !postgresqlInputOption.InputOptionColumnOptions.IsUnknown() {
			diags := postgresqlInputOption.InputOptionColumnOptions.ElementsAs(ctx, &columnOptions, false)
			if diags.HasError() {
				return nil
			}
		} else {
			columnOptions = []InputOptionColumnOptions{}
		}
	} else {
		columnOptions = []InputOptionColumnOptions{}
	}

	customVarSettings := common.ExtractCustomVariableSettings(ctx, postgresqlInputOption.CustomVariableSettings)

	return &inputOptionParameters.UpdatePostgreSQLInputOptionInput{
		Database:                  postgresqlInputOption.Database.ValueStringPointer(),
		Schema:                    model.NewNullableString(postgresqlInputOption.Schema),
		Table:                     model.NewNullableString(postgresqlInputOption.Table),
		Query:                     model.NewNullableString(postgresqlInputOption.Query),
		IncrementalColumns:        model.NewNullableString(postgresqlInputOption.IncrementalColumns),
		LastRecord:                model.NewNullableString(postgresqlInputOption.LastRecord),
		IncrementalLoadingEnabled: postgresqlInputOption.IncrementalLoadingEnabled.ValueBoolPointer(),
		FetchRows:                 model.NewNullableInt64(postgresqlInputOption.FetchRows),
		ConnectTimeout:            model.NewNullableInt64(postgresqlInputOption.ConnectTimeout),
		SocketTimeout:             model.NewNullableInt64(postgresqlInputOption.SocketTimeout),
		SourceTimeZone:            model.NewNullableString(postgresqlInputOption.SourceTimeZone),
		PostgreSQLConnectionID:    postgresqlInputOption.PostgreSQLConnectionID.ValueInt64Pointer(),
		InputOptionColumns:        toPostgresqlInputOptionColumnsInput(columnOptionValues),
		InputOptionColumnOptions:  model.WrapObjectList(toInputOptionColumnOptions(columnOptions)),
		CustomVariableSettings:    model.ToCustomVariableSettingInputs(customVarSettings),
	}
}

func toPostgresqlInputOptionColumnsInput(columns []PostgreSQLInputOptionColumn) []inputOptionParameters.PostgreSQLInputOptionColumn {
	if columns == nil {
		return nil
	}

	inputs := make([]inputOptionParameters.PostgreSQLInputOptionColumn, 0, len(columns))
	for _, column := range columns {
		inputs = append(inputs, inputOptionParameters.PostgreSQLInputOptionColumn{
			Name: column.Name.ValueString(),
			Type: column.Type.ValueString(),
		})
	}
	return inputs
}

func toInputOptionColumnOptions(options []InputOptionColumnOptions) *[]inputOptionParameters.InputOptionColumnOptions {
	if options == nil {
		return nil
	}

	inputs := make([]inputOptionParameters.InputOptionColumnOptions, len(options))
	for i, option := range options {
		inputs[i] = inputOptionParameters.InputOptionColumnOptions{
			ColumnName:      option.ColumnName.ValueString(),
			ColumnValueType: option.ColumnValueType.ValueString(),
		}
	}

	return &inputs
}
