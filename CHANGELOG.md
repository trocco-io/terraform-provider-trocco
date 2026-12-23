## 0.39.0

FEATURES:
- `trocco_job_definition` resource:
  - Added `source_time_zone` to `postgresql_input_option` and `sqlserver_input_option`. It sets the time zone (IANA format, e.g. `Asia/Tokyo`) used to interpret date-time columns without time zone information (PostgreSQL `timestamp`, SQL Server `datetime` and `datetime2`). It is not applied to `date` or `time` columns.
- `trocco_job_definition`, `trocco_bigquery_datamart_definition`, `trocco_snowflake_datamart_definition`, and `trocco_dbt_job_definition` resources:
  - Added `minute`, `month_start`, `month_end`, and `prev_month_end` to the supported `unit` values in `custom_variable_settings`
- `trocco_connection` resource:
  - Added `snowflake_jdbc_3_24_2` and `snowflake_jdbc_4_4_1` to the supported `driver` values for `snowflake` connection type
  - Added `postgresql_42_7_4` to the supported `driver` values for `postgresql` connection type
- `trocco_pipeline_definition` resource:
  - Added `transfer_files`, `transfer_byte`, and `skipped_files` to the supported `variable` values in if/else task conditions. `task_key` is required when using them.

DEPRECATIONS:
- `trocco_job_definition` resource:
  - Deprecated `default_time_zone` in `postgresql_input_option` and `sqlserver_input_option`. It never had an effect on transfers. Use `source_time_zone` instead. Existing configurations that set it continue to work and show a deprecation warning. The provider no longer sends it to the API.
  - `default_time_zone` no longer defaults to `UTC`. For job definitions that do not set it, the first plan after upgrading shows a one-time in-place update of `default_time_zone` from `"UTC"` to `null`. This has no effect on transfers, and the difference is gone after one apply.

## 0.38.0

BREAKING CHANGES:
- Removed support for the closed `india` and `korea` TROCCO regions; the provider `region` attribute now accepts only `japan`. Existing configurations using `region = "india"` or `region = "korea"` will fail validation.

FEATURES:
- `trocco_bigquery_datamart_definition` resource:
  - Added quality check attributes: `quality_check_enabled`, `quality_check_on_violation`, and the `quality_check_lookback_period_*` attributes
  - Added `quality_check_failed` and `schema_evolution_detected` to the supported `notify_when` values in `notifications`
- `trocco_job_definition` resource:
  - Added `gzip` and `bzip2` to `s3_input_option.decompression_type`. Auto-detection of gzip/bzip2 only runs when data settings are generated in the TROCCO UI, so specify them explicitly for job definitions managed by Terraform.

CHORE:
- Fixed the resource type name in the `trocco_resource_group` import example
- Moved development to a private repository; this public repository is now a read-only mirror and remains the release source for the Terraform Registry

## 0.37.0

FEATURES:
- `trocco_snowflake_datamart_definition` resource:
  - Added new resource to manage Snowflake datamart definitions, supporting `append`, `truncate`, `replace`, `incremental`, and `scd_type_2` write dispositions and quality checks
- `trocco_bigquery_datamart_definition` resource:
  - Added `table_description` and `column_descriptions` attributes (available only in `insert` mode)
  - Added support for `http` notification destinations in `notifications`
- `trocco_notification_destination` resource:
  - Added support for `http` type with `http_config` block (`name`, `url`, `description`, `headers`, `query_params`)
- `trocco_job_definition` resource:
  - Added support for `oracle` input option
  - Added support for `sqlserver` input option
  - Added `self_hosted_runner_cluster_id` attribute to run the job on a self-hosted runner cluster
  - Added support for `http` notification destinations in `notifications` via `http_notification_destination_id`
- `trocco_pipeline_definition` resource:
  - Added support for `http` notification destinations in `notifications` via `http_config` block
- `trocco_connection` resource:
  - Added support for `oracle` connection type
  - Added support for `sqlserver` connection type
  - Added `client_certificate`, `client_certificate_password`, and `client_certificate_enabled` attributes for `kintone` connection type to connect through kintone secure access

BUG FIXES:
- `trocco_pipeline_definition` resource:
  - Fixed `custom_variable_loop.{bigquery,redshift,snowflake}_config.variables` being sent to TROCCO in alphabetical order instead of the configured order by changing the attribute from a set to a list
    - After upgrading, `terraform plan` may show an update for `variables` if the configured order differs from the order stored in TROCCO. Applying it restores the configured order, which is the intended behavior.
- `trocco_notification_destination` resource:
  - Changing `type` now forces replacement instead of an in-place update, which could overwrite an unrelated notification destination
- `trocco_job_definition` and `trocco_bigquery_datamart_definition` resources:
  - Fixed `Provider produced inconsistent result after apply` when `notifications = []` is configured
- `trocco_connection` resource:
  - `ssl_enabled` now defaults to `false` for `redshift` connection type, so omitting it no longer causes a permanent diff
- Fixed documented `trocco_job_definition` examples that failed to plan because of `json_expand_columns = []`

CHORE:
- Updated Go to 1.27.3 and golangci-lint to v2.15.0

## 0.36.0

FEATURES:
- `trocco_custom_connector_input` resource:
  - Added new resource to manage custom connector input definitions
- `trocco_custom_connector_output` resource:
  - Added new resource to manage custom connector output definitions
- `trocco_connection` resource:
  - Added support for `custom_connector` type
- `trocco_job_definition` resource:
  - Added support for `custom_connector` input option
  - Added support for `custom_connector` output option

BUG FIXES:
- `trocco_job_definition` resource:
  - Fixed `Provider produced inconsistent result after apply` on `databricks_output_option` column options by validating `timestamp_format` and `timezone` against `value_type` instead of `type`, mirroring the API's rule

CHORE:
- Changed E2E tests to run on push to `main` instead of on pull request

## 0.35.0

FEATURES:
- `trocco_pipeline_definition` resource:
  - Added support for `databricks_data_check` task type
  - Added `ignore_result` attribute to `bigquery_data_check_config`, `snowflake_data_check_config`, `redshift_data_check_config`, and `databricks_data_check_config`

## 0.34.0

BREAKING CHANGES:
- `notifications` changed from a set to a list in `trocco_pipeline_definition`, `trocco_job_definition`, and `trocco_bigquery_datamart_definition`:
  - This changes the internal state representation of `notifications`. After upgrading, resources that manage `notifications` require a state re-import:
    ```sh
    terraform state rm <resource_address>
    terraform import <resource_address> <id>
    terraform plan  # should report no changes
    ```
  - No action is required if `notifications` is not managed in your Terraform configuration.

BUG FIXES:
- `trocco_pipeline_definition`, `trocco_job_definition`, and `trocco_bigquery_datamart_definition` resources:
  - Fixed `Provider produced inconsistent result after apply` on `notifications` by changing the attribute from a set to a list and aligning state with the configured ordering

## 0.33.0

FEATURES:
- `trocco_dbt_git_repository` resource:
  - Added new resource to manage dbt Git repositories
- `trocco_dbt_job_definition` resource:
  - Added new resource to manage dbt job definitions

BUG FIXES:
- Improved Unknown value handling in `UniqueTeamValidator` to avoid false validation errors

## 0.32.0

FEATURES:
- `trocco_bigquery_datamart_definition` resource:
  - Added support for `incremental` write disposition
  - Added support for `scd_type_2` write disposition

CHORE:
- Split job definition resource tests into per-connector files for improved maintainability

## 0.31.0

FEATURES:
- `trocco_connection` resource:
  - Added support for `marketo` (Adobe Engage) type
  - Added support for `pagerduty` type
- `trocco_job_definition` resource:
  - Added support for `marketo` (Adobe Engage) input option
  - Added support for `pagerduty` input option

## 0.30.1

CHORE:
- Updated GitHub Actions workflows for Node.js 24 compatibility
- Fixed Terraform example formatting and added CI format check
- Fixed missing type in `trocco_notification_destination` import example

## 0.30.0

FEATURES:
- `trocco_connection` resource:
  - Added support for Workload Identity Federation (WIF) authentication in `bigquery` type
- `trocco_job_definition` resource:
  - Added support for `facebook_ads_insights` input option

BUG FIXES:
- `trocco_job_definition` resource:
  - Made `formatter_type` required in `s3` output option to prevent API call failures when omitted
  - Removed undocumented `has_parser` field that was silently ignored by the API

## 0.29.0

FEATURES:
- `trocco_connection` resource:
  - Added support for `redshift` type
- `trocco_job_definition` resource:
  - Added support for `redshift` input option
  - Added support for `redshift` output option
  - Added support for `yahoo_ads_api_ydn` input option
  - Added nested field support for RECORD type in `bigquery` output option
  - Added `batch_size` support for `salesforce` output option
  - Added `update_key` support for `salesforce` output option
  - Added JSON column type support in CSV parser

## 0.28.1

CHORE:
- Fixed goreleaser configuration to explicitly exclude windows/arm (32-bit) due to Go 1.26 discontinuing support for this platform

## 0.28.0
FEATURES:
- `trocco_connection` resource:
  - Added support for `google_drive` type
- `trocco_job_definition` resource:
  - Added support for `google_drive` input option
  - Added support for `google_drive` output option
  - Added support for JSON column type in `bigquery` output option

## 0.27.0
FEATURES:
- `trocco_job_definition` resource:
  - Added support for `gcs` output option

## 0.26.0
FEATURES:
- `trocco_connection` resource:
  - Added support for `mongodb` type with replica set and read preference tags configuration
- `trocco_job_definition` resource:
  - Added support for `mongodb` input option

## 0.25.0
FEATURES:
- `trocco_job_definition` resource:
  - Added support for `google_ads` input option
  - Added support for `hubspot` output option
  - Added support for `s3` output option

## 0.24.0
FEATURES:
- `trocco_job_definition` resource:
  - Added support for `postgresql` output option
  - Added support for `mysql` output option
- `trocco_pipeline_definition` resource:
  - Added support for if-else task type

CHORE:
- Added `generate-tf-provider-requirements` Claude code command for automating Terraform provider requirements documentation generation
- Removed unused issue-comment-triage and lock workflow

## 0.23.0
FEATURES:
- `trocco_connection` resource:
  - Added support for `sftp` type
- `trocco_job_definition` resource:
  - Added support for `sftp` input option with CSV parser
  - Added support for `sftp` output option with CSV and JSONL formatters
  - Added support for `kintone` output option

## 0.22.0
FEATURES:
- `trocco_job_definition` resource:
  - Added support for `hubspot` input option

CHORE:
- Fixed goreleaser archives.format deprecation

## 0.21.0
FEATURES:
- `trocco_connection` resource:
  - Added support for `databricks` type
- `trocco_job_definition` resource:
  - Added support for `databricks` input option
  - Added support for `databricks` output option

## 0.20.0
- `trocco_user` resource:
  - Added support for `password_auto_generated` field for user invitations with auto-generated passwords
- Refactored codebase to reduce duplicate code by introducing generic helper functions
- Standardized package aliases throughout codebase to follow Go naming conventions (affects 87+ files)
- Removed PlanModifiers to improve code maintainability
- Improved code quality with better error handling for empty schedules
- Enhanced type safety while maintaining backward compatibility

## 0.19.0
- Added ad hoc testing infrastructure and configuration with new test-adhoc command
- Updated testify from v1.8.3 to v1.10.0
- Updated terraform plugin dependencies
- Updated golangci-lint to v2.2.0
- Improved code documentation with connection type comments
- Improved code quality with enhanced linting and context handling
- Improved acceptance test readability and maintainability
- Added error handling for response body close operations
- Removed unused duplicate testdata files
- Changed internal column types from int32 to int64 for consistency

## 0.18.0
FEATURES:
- `trocco_pipeline_definition` resource:
  - Changed `tasks` from `List` to `Set` type to improve consistency and avoid ordering issues
  - Added comprehensive validation for custom variable loop configurations
  - Added new examples for various custom variable loop configurations

CHORE:
- Renamed file paths and variables for consistency:
  - `filter_unixtime_conversion.go` → `filter_unix_time_conversion.go`
  - `trocco_tranfer.tf` → `trocco_transfer.tf`
- Fixed documentation inconsistencies and typos in resource attributes
- Switched from `int32` to `int64` types throughout the codebase
- Added styleguide documentation with validation best practices
- Enhanced validation for team resources
- Added comprehensive unit tests for validators

## 0.17.0
FEATURES:
- `trocco_job_definition` resource:
  - Added support for `http` input option with comprehensive HTTP data fetching capabilities
    - Supports various HTTP methods (GET, POST), pagination (offset, cursor), and multiple parsers (CSV, JSONL, JSONPath, LTSV, Excel, XML)
    - Includes request/response configuration options like headers, parameters, timeouts, and retry settings
- `trocco_pipeline_definition` resource:
  - Changed `notifications` from `List` to `Set` type to improve consistency and avoid ordering issues

CHORE:
- Updated Go version from 1.21 to 1.23.0
- Updated multiple dependencies including:
  - terraform-plugin-docs: 0.19.4 → 0.21.0
  - terraform-plugin-framework: 1.11.0 → 1.15.0
  - terraform-plugin-go: 0.23.0 → 0.27.0
  - Various other dependency updates for improved security and performance
- Added comprehensive validation for HTTP input options
- Enhanced documentation with HTTP input option examples

## 0.16.0
FEATURES:
- `trocco_job_definition` resource:
  - Changed `bigquery_output_option_clustering_fields` and `bigquery_output_option_merge_keys` from `List` to `Set` type
  - Made `bigquery_output_option_clustering_fields` and `bigquery_output_option_merge_keys` optional instead of required
  - Added validation for `bigquery_output_option_merge_keys` to be required only when `mode` is `merge`
- Added new plan modifiers:
  - `EmptyListForNull` and `EmptySetForNull` to avoid unnecessary diffs

CHORE:
- Added review workflow documentation
- Added `.gitignore` for logs directory

## 0.15.2
CHORE:
- Add validation for `before_load` in `trocco_bigquery_datamart_definition` resource
  - `before_load` is only available when `write_disposition` is "append"
- Use custom type TrimmedStringValue in `pipeline_definition` resource
  - `description` field

## 0.15.1
CHORE:
- Add tests
- Fix GitHub Actions timeout settings
- Update fields to use TrimmedStringValue custom type
    - `before_load` in `trocco_bigquery_datamart_definition` resource
    - `message` in `trocco_bigquery_datamart_definition.notifications` resource
    - `message` in `trocco_job_definition.notifications` resource
    - `message` in `trocco_pipeline_definition.notifications` resource

## 0.15.0
FEATURES:
- Added support for `yahoo_ads_api_yss` input option in `trocco_job_definition` resource.

CHORE:
- Use custom type TrimStringValue in `pipeline_definition` resource.
    - `bigquery_data_check_config.query`
    - `redshift_data_check_config.query`
    - `snowflake_data_check_config.query`
- Add tests & coverage report.
- Fix connection types in documentation.
- Fix import block example in documentation.

## 0.14.0
FEATURES:
- Added `kintone` input in `trocco_job_definition` resource.

CHORE:
- Add pinact-action

## 0.13.0
FEATURES:
- Added `trocco_notification_destination` resource.

CHORE:
- Fix `custom_variable_settings` in `trocco_bigquery_datamart_definition` resource.

## 0.12.0
FEATURES:
- Added `kintone` type for `trocco_connection` resource.
- Added `google_analytics4` input for `trocco_job_definition` resource.

CHORE:
- Fix validation for importing `trocco_user` resource.

## 0.11.0
FEATURES:
- Added `google_analytics4` type for `trocco_connection` resource.

CHORE:
- Add Import block examples.
- Ignore target for e2e and tests.

## 0.10.0
FEATURES:
- Added `postgresql` input in `trocco_job_definition` resource.

CHORE:
- Added key to `trocco_pipeline_definition` resource with terraform import.
- Fix version setting in UserAgent

## 0.9.0
FEATURES:
- Added `postgresql` type for `trocco_connection` resource.
- Added `google_spreadsheets` input/output in `trocco_job_definition` resource.
- Added `driver` for `trocco_connection` resource in `snowflake` and `mysql`.

CHORE:
- Fix datamart label change
- Fix examples in sample label color
- Update documentation & examples
- Added E2E testings with GitHub Actions
- Fix problems on importing trocco_job_definition

## 0.8.0
FEATURES:
- Added `salesforce` and `google_spreadsheets` type for `trocco_connection` resource.
- Added `salesforce` input/output in `trocco_job_definition` resource.

CHORE:
- Remove `auto_create_table` option from `bigquery` output for `trocco_job_definition` resource.
- Update documentation & examples

## 0.7.0
FEATURES:
- Added `snowflake` input/output in `trocco_job_definition` resource.
- Added `s3` type for `trocco_connection` resource.

## 0.6.0
FEATURES:
- Added `resource_group` resource.
- Added `label` resource.
- Added `mysql` type for `trocco_connection` resource.

## 0.5.0
FEATURES:
- Added `trocco_job_definition` resource.
- Added `trocco_pipeline_definition` resource.

CHORE:
- Suppressed unnecessary diffs.

## 0.4.0
FEATURES:
- Supported `gcs` type for `trocco_connection` resource.

CHORE:
- Improved error messages.

## 0.3.0
FEATURES:
- Added `trocco_team` resource.

## 0.2.1
CHORE:
- Set provider version in the user agent for API calls.

## 0.2.0
FEATURES:
- Added `trocco_connection` resource.
- Added `trocco_user` resource.

## 0.1.4
CHORE:
- Reduction in the number of TROCCO API calls

## 0.1.3
CHORE:
- Updated terraform-plugin-framework to v1.11.0 from v1.10.0

## 0.1.2
CHORE:
- Refined error messages when API error occur.

## 0.1.1
FEATURES:
- Added `trocco_bigquery_datamart_definition` resource.
