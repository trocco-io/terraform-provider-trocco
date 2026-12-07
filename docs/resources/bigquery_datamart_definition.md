---
page_title: "trocco_bigquery_datamart_definition Resource - trocco"
subcategory: ""
description: |-
  Provides a TROCCO datamart definitions for Google BigQuery resource.
---

# trocco_bigquery_datamart_definition (Resource)

Provides a TROCCO datamart definitions for Google BigQuery resource.

## Example Usage

### Minimum

```terraform
resource "trocco_bigquery_datamart_definition" "minimum" {
  name                     = "example_minimum"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"
}
```

### With Optional Fields

```terraform
resource "trocco_bigquery_datamart_definition" "with_optionals" {
  name                     = "example_with_optionals"
  description              = "This is an example with optional fields"
  is_runnable_concurrently = false
  resource_group_id        = 1
  custom_variable_settings = [
    {
      name  = "$string$",
      type  = "string",
      value = "foo",
    },
    {
      name      = "$timestamp$",
      type      = "timestamp",
      quantity  = 1,
      unit      = "hour",
      direction = "ago",
      format    = "%Y-%m-%d %H:%M:%S",
      time_zone = "Asia/Tokyo",
    }
  ]
  bigquery_connection_id = 1
  query                  = "SELECT * FROM tables"
  query_mode             = "insert"
  destination_dataset    = "dist_datasets"
  destination_table      = "dist_tables"
  write_disposition      = "append"
}
```

### Insert Mode

```terraform
resource "trocco_bigquery_datamart_definition" "insert_mode" {
  name                     = "example_insert_mode"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"
  before_load              = "DELETE FROM tables WHERE created_at < '2024-01-01'"
  partitioning             = "time_unit_column"
  partitioning_time        = "DAY"
  partitioning_field       = "created_at"
  clustering_fields        = ["id", "name"]
  table_description        = "Table description"
  column_descriptions = [
    {
      name        = "id"
      description = "Primary key"
    },
    {
      name        = "name"
      description = "Name of the record"
    },
  ]
}
```

### Query Mode

```terraform
resource "trocco_bigquery_datamart_definition" "query_mode" {
  name                     = "example_query_mode"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "query"
  location                 = "asia-northeast1"
}
```

### With Schedules

```terraform
resource "trocco_bigquery_datamart_definition" "with_schedules" {
  name                     = "example_with_schedules"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"
  schedules = [
    {
      frequency = "hourly"
      minute    = 0
      time_zone = "Asia/Tokyo"
    },
    {
      frequency = "daily"
      hour      = 0
      minute    = 0
      time_zone = "Asia/Tokyo"
    },
    {
      frequency   = "weekly"
      day_of_week = 0
      hour        = 0
      minute      = 0
      time_zone   = "Asia/Tokyo"
    },
    {
      frequency = "monthly"
      day       = 1
      hour      = 0
      minute    = 0
      time_zone = "Asia/Tokyo"
    }
  ]
}
```

### With Notifications

```terraform
resource "trocco_bigquery_datamart_definition" "with_notifications" {
  name                     = "example_with_notifications"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"
  notifications = [
    {
      destination_type  = "slack"
      slack_channel_id  = 1
      notification_type = "job"
      notify_when       = "finished"
      message           = "@here Job finished."
    },
    {
      destination_type  = "email"
      email_id          = 1
      notification_type = "record"
      record_count      = 100
      record_operator   = "below"
      message           = "Record count is below 100."
    },
    {
      destination_type                 = "http"
      http_notification_destination_id = 1
      notification_type                = "job"
      notify_when                      = "failed"
      message                          = "{\"text\": \"Job failed.\"}"
    }
  ]
}
```

### With Schema Evolution Notifications

```terraform
resource "trocco_bigquery_datamart_definition" "with_schema_evolution_notifications" {
  name                     = "example_with_schema_evolution_notifications"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "incremental"
  merge_keys               = ["id"]
  on_matched_action        = "upsert"
  schema_evolution_mode    = "detect_only"
  notifications = [
    {
      destination_type  = "slack"
      slack_channel_id  = 1
      notification_type = "job"
      notify_when       = "schema_evolution_detected"
      message           = "@here A schema change was detected."
    }
  ]
}
```

### With Quality Checks

```terraform
resource "trocco_bigquery_datamart_definition" "with_quality_checks" {
  name                     = "example_with_quality_checks"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"

  quality_check_enabled                     = true
  quality_check_on_violation                = "warn"
  quality_check_lookback_period_column      = "updated_at"
  quality_check_lookback_period_column_type = "TIMESTAMP"
  quality_check_lookback_period_timezone    = "Asia/Tokyo"
  quality_check_lookback_period_from        = 3
  quality_check_lookback_period_to          = 0
  quality_check_lookback_period_unit        = "days"
  quality_checks = [
    {
      check_type   = "not_null"
      column_names = ["id"]
    },
    {
      check_type   = "composite_unique"
      column_names = ["id", "updated_at"]
    }
  ]

  notifications = [
    {
      destination_type  = "slack"
      slack_channel_id  = 1
      notification_type = "job"
      notify_when       = "quality_check_failed"
      message           = "@here A quality check was violated."
    }
  ]
}
```

### With Labels

```terraform
resource "trocco_bigquery_datamart_definition" "with_labels" {
  name                     = "example_with_labels"
  is_runnable_concurrently = false
  bigquery_connection_id   = 1
  query                    = "SELECT * FROM tables"
  query_mode               = "insert"
  destination_dataset      = "dist_datasets"
  destination_table        = "dist_tables"
  write_disposition        = "append"
  labels = [
    {
      name = "test_label_1"
    },
    {
      name = "test_label_2"
    }
  ]
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `bigquery_connection_id` (Number) ID of the BigQuery connection which is used to communicate with Google BigQuery
- `is_runnable_concurrently` (Boolean) Specifies whether or not to run a job if another job with the same datamart definition is running at the time the job is run
- `name` (String) Name of the datamart definition. It must be less than 256 characters
- `query` (String) Query to be executed.
- `query_mode` (String) The following query modes are supported: `insert`, `query`. You can simply specify the query and the destination table in insert mode. In query mode, you can write and execute any DML/DDL statement

### Optional

- `before_load` (String) The query to be executed before loading the data into the destination table. Available only in `insert` mode
- `clustering_fields` (List of String) Column names to be used for clustering. At most 4 fields can be specified. Available only in `insert` mode
- `column_descriptions` (Attributes List) Descriptions of the destination table columns. Only the specified columns are reflected in the BigQuery column descriptions after the job runs. The order of the array is preserved. Available only in `insert` mode (see [below for nested schema](#nestedatt--column_descriptions))
- `custom_variable_settings` (Attributes List) (see [below for nested schema](#nestedatt--custom_variable_settings))
- `description` (String) Description of the datamart definition. It must be at least 1 character
- `destination_dataset` (String) Destination dataset where the query result will be inserted. Required in `insert` mode
- `destination_table` (String) Destination table where the query result will be inserted. Required in `insert` mode
- `incremental_column` (String) Incremental reference column. Required when `write_disposition` is `scd_type_2`
- `labels` (Attributes Set) Labels to be attached to the datamart definition (see [below for nested schema](#nestedatt--labels))
- `location` (String) The location where the query will be executed. If not specified, the location is automatically determined by Google BigQuery. Available only in `query` mode
- `lookback_period_column` (String) Column name for the lookback period. Available when `write_disposition` is `incremental` or `scd_type_2`
- `lookback_period_column_type` (String) Data type of the lookback period column. The following types are supported: `TIMESTAMP`, `DATETIME`, `DATE`
- `lookback_period_from` (Number) Start value of the lookback period
- `lookback_period_timezone` (String) Timezone for the lookback period
- `lookback_period_to` (Number) End value of the lookback period
- `lookback_period_unit` (String) Unit of the lookback period. The following units are supported: `days`, `hours`
- `merge_keys` (List of String) Key columns to uniquely identify records. Required when `write_disposition` is `incremental` or `scd_type_2`
- `notifications` (Attributes List) Notifications to be attached to the datamart definition (see [below for nested schema](#nestedatt--notifications))
- `on_matched_action` (String) Behavior when a record with a matching key exists. The following actions are supported: `upsert`, `skip`. Required when `write_disposition` is `incremental`
- `partitioning` (String) The following partitioning types are supported: `ingestion_time`, `time_unit_column`. In the case of `ingestion_time`, partitions are cut based on TROCCO's job execution time. In the case of `time_unit_column`, partitioning is done based on the reference column. Available only in `insert` mode
- `partitioning_field` (String) Column name to be used for partitioning. Required when `partitioning` is `time_unit_column`
- `partitioning_time` (String) The granularity of table partitioning. The following units are supported: `DAY`, `HOUR`, `MONTH`, `YEAR`. Required when `partitioning` is set
- `quality_check_enabled` (Boolean) Whether to run quality checks against the destination table after loading. Defaults to `false`. Available only in `insert` mode
- `quality_check_lookback_period_column` (String) Column name for the lookback period for quality checks. Available when `quality_check_enabled` is `true`
- `quality_check_lookback_period_column_type` (String) Data type of the lookback period column for quality checks. The following types are supported: `TIMESTAMP`, `DATETIME`, `DATE`
- `quality_check_lookback_period_from` (Number) Start value of the lookback period for quality checks
- `quality_check_lookback_period_timezone` (String) Timezone for the lookback period for quality checks
- `quality_check_lookback_period_to` (Number) End value of the lookback period for quality checks
- `quality_check_lookback_period_unit` (String) Unit of the lookback period for quality checks. The following units are supported: `days`, `hours`
- `quality_check_on_violation` (String) Behavior when a quality check is violated. `fail` marks the job as failed; `warn` keeps the job succeeded and triggers `quality_check_failed` notifications. Required when `quality_check_enabled` is `true`
- `quality_checks` (Attributes List) Quality checks to run against the destination table after loading. The order is preserved. Required when `quality_check_enabled` is `true` (see [below for nested schema](#nestedatt--quality_checks))
- `resource_group_id` (Number) ID of the resource group to which the datamart definition belongs
- `schedules` (Attributes Set) Schedules to be attached to the datamart definition (see [below for nested schema](#nestedatt--schedules))
- `schema_evolution_mode` (String) Schema evolution mode. The following modes are supported: `detect_only`, `auto_add_column`. Available when `write_disposition` is `incremental` or `scd_type_2`
- `table_description` (String) Description of the destination table. It is reflected in the BigQuery table description after the job runs. It must be at most 1024 characters. Available only in `insert` mode
- `write_disposition` (String) The following write dispositions are supported: `append`, `truncate`, `incremental`, `scd_type_2`. Required in `insert` mode

### Read-Only

- `id` (Number) The ID of the datamart definition
- `is_current_column` (String) SCD Type 2 is-current flag column name. Fixed value: `trocco_is_current`
- `valid_from_column` (String) SCD Type 2 valid-from column name. Fixed value: `trocco_valid_from`
- `valid_to_column` (String) SCD Type 2 valid-to column name. Fixed value: `trocco_valid_to`

<a id="nestedatt--column_descriptions"></a>
### Nested Schema for `column_descriptions`

Required:

- `description` (String) Description of the column. It must be at most 1024 characters. Specifying an empty string removes the description of the column in BigQuery after the job runs
- `name` (String) Column name. It must start with a letter or underscore and contain only letters, digits, and underscores


<a id="nestedatt--custom_variable_settings"></a>
### Nested Schema for `custom_variable_settings`

Required:

- `name` (String) Custom variable name. It must start and end with `$`
- `type` (String) Custom variable type. The following types are supported: `string`, `timestamp`, `timestamp_runtime`

Optional:

- `direction` (String) Direction of the diff from context_time. The following directions are supported: `ago`, `later`. Required in `timestamp` and `timestamp_runtime` types
- `format` (String) Format used to replace variables. Required in `timestamp` and `timestamp_runtime` types
- `quantity` (Number) Quantity used to calculate diff from context_time. Required in `timestamp` and `timestamp_runtime` types
- `time_zone` (String) Time zone used to format the timestamp. Required in `timestamp` and `timestamp_runtime` types
- `unit` (String) Time unit used to calculate diff from context_time. The following units are supported: `minute`, `hour`, `date`, `month`, `month_start`, `month_end`, `prev_month_end`. Required in `timestamp` and `timestamp_runtime` types
- `value` (String) Fixed string which will replace variables at runtime. Required in `string` type


<a id="nestedatt--labels"></a>
### Nested Schema for `labels`

Required:

- `name` (String) The name of the label

Read-Only:

- `id` (Number) The ID of the label


<a id="nestedatt--notifications"></a>
### Nested Schema for `notifications`

Required:

- `destination_type` (String) Destination service where the notification will be sent. The following types are supported: `slack`, `email`, `http`
- `message` (String) The message to be sent with the notification
- `notification_type` (String) Category of condition. The following types are supported: `job`, `record`

Optional:

- `email_id` (Number) ID of the email used to send notifications. Required when `destination_type` is `email`
- `http_notification_destination_id` (Number) ID of the HTTP notification destination used to send notifications. Required when `destination_type` is `http`
- `notify_when` (String) Specifies the job status that triggers a notification. The following types are supported: `finished` (the job finished regardless of the result), `failed` (the job failed), `quality_check_failed` (the job succeeded but at least one quality check was violated; fires only when `quality_check_on_violation` is `warn`), `schema_evolution_detected` (a schema change was detected regardless of the job result; requires `schema_evolution_mode` with `write_disposition` `incremental` or `scd_type_2`). Required when `notification_type` is `job`
- `record_count` (Number) The number of records to be used for condition. Required when `notification_type` is `record`
- `record_operator` (String) Operator to be used for condition. The following operators are supported: `above`, `below`. Required when `notification_type` is `record`
- `slack_channel_id` (Number) ID of the slack channel used to send notifications. Required when `destination_type` is `slack`

Read-Only:

- `id` (Number) Server-assigned ID of the notification. Unique within `(notification_type, destination_type)` for matching across API responses.


<a id="nestedatt--quality_checks"></a>
### Nested Schema for `quality_checks`

Required:

- `check_type` (String) Type of the quality check. The following types are supported: `not_null`, `unique`, `composite_unique`
- `column_names` (List of String) Column names to be checked. At least 1 column must be specified


<a id="nestedatt--schedules"></a>
### Nested Schema for `schedules`

Required:

- `frequency` (String) Frequency of automatic execution. The following frequencies are supported: `hourly`, `daily`, `weekly`, `monthly`
- `minute` (Number) Value of minute. Required for all schedules
- `time_zone` (String) Time zone to be used for calculation

Optional:

- `day` (Number) Value of day. Required in `monthly` schedule
- `day_of_week` (Number) Value of day of week. Sunday - Saturday is represented as 0 - 6. Required in `weekly` schedule
- `hour` (Number) Value of hour. Required in `daily`, `weekly`, and `monthly` schedules




## Import

Import is supported using the following syntax:

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import trocco_bigquery_datamart_definition (Resource). For example:

```terraform
import {
  id = 1
  to = trocco_bigquery_datamart_definition.example
}
```

Using the [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import):

```shell
terraform import trocco_bigquery_datamart_definition.example <id>
```

