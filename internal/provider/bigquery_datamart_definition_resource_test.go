package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDatamartDefinitionResourceForBigquery(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_bigquery_datamart"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/create.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_bigquery_datamart"),
					resource.TestCheckResourceAttr(resourceName, "query", "    SELECT * FROM examples\n"),
					resource.TestCheckResourceAttr(resourceName, "before_load", "    DELETE FROM examples\n    WHERE created_at < '2024-01-01'\n"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryNotifications(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_bigquery_datamart_notifications"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/create.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_bigquery_datamart_notifications"),
					resource.TestCheckResourceAttr(resourceName, "query", "    SELECT * FROM examples\n"),
					// Verify that the slack notification message is correctly set
					resource.TestCheckResourceAttr(resourceName, "notifications.0.message", "This is a multi-line message\nwith several lines\n  and some indentation\n    to test TrimmedStringType\n"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.destination_type", "slack"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notification_type", "job"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notify_when", "finished"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.0.id"),
					// Verify that the email notification message is correctly set
					resource.TestCheckResourceAttr(resourceName, "notifications.1.message", "  This is another multi-line message\nwith leading and trailing whitespace\n  \n  to test TrimmedStringType\n  \n"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.destination_type", "email"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notification_type", "record"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.record_count", "100"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.record_operator", "above"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.1.id"),
				),
			},
			// Reordering the notifications in config should be reflected in state
			// without leaving a perpetual diff after refresh.
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/reorder.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "notifications.0.destination_type", "email"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.destination_type", "slack"),
				),
			},
			// Multiple notifications sharing the same (type, destination_type)
			// must keep their distinct destination IDs without being swapped.
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/multiple_slack.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "notifications.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.destination_type", "slack"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notification_type", "job"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notify_when", "finished"),
					resource.TestCheckResourceAttrPair(resourceName, "notifications.0.slack_channel_id", "trocco_notification_destination.slack", "id"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.destination_type", "slack"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notification_type", "job"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notify_when", "failed"),
					resource.TestCheckResourceAttrPair(resourceName, "notifications.1.slack_channel_id", "trocco_notification_destination.slack_b", "id"),
				),
			},
			// HTTP notification destination for both job and record notifications
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/http.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "notifications.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.destination_type", "slack"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notification_type", "job"),
					resource.TestCheckResourceAttrPair(resourceName, "notifications.0.slack_channel_id", "trocco_notification_destination.slack", "id"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.destination_type", "http"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notification_type", "job"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notify_when", "failed"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.message", "{\"text\": \"datamart job failed\"}"),
					resource.TestCheckResourceAttrPair(resourceName, "notifications.1.http_notification_destination_id", "trocco_notification_destination.http", "id"),
					resource.TestCheckNoResourceAttr(resourceName, "notifications.1.slack_channel_id"),
					resource.TestCheckNoResourceAttr(resourceName, "notifications.1.email_id"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.1.id"),
					resource.TestCheckResourceAttr(resourceName, "notifications.2.destination_type", "http"),
					resource.TestCheckResourceAttr(resourceName, "notifications.2.notification_type", "record"),
					resource.TestCheckResourceAttr(resourceName, "notifications.2.record_count", "100"),
					resource.TestCheckResourceAttr(resourceName, "notifications.2.record_operator", "above"),
					resource.TestCheckResourceAttrPair(resourceName, "notifications.2.http_notification_destination_id", "trocco_notification_destination.http", "id"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.2.id"),
				),
			},
			// Refreshing should not produce a diff
			{
				Config:   providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/http.tf"),
				PlanOnly: true,
			},
		},
	})
}

// Regression test: an explicitly configured `notifications = []` must survive
// apply as an empty list, not become null.
func TestAccDatamartDefinitionResourceForBigqueryNotificationsEmptyList(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_notifications_empty"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/empty.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_notifications_empty"),
					resource.TestCheckResourceAttr(resourceName, "notifications.#", "0"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryNotificationsNotifyWhen(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_bigquery_datamart_notify_when"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/notifications/notify_when.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_bigquery_datamart_notify_when"),
					resource.TestCheckResourceAttr(resourceName, "schema_evolution_mode", "detect_only"),
					resource.TestCheckResourceAttr(resourceName, "notifications.#", "2"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.0.id"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notify_when", "schema_evolution_detected"),
					resource.TestCheckResourceAttrSet(resourceName, "notifications.1.id"),
					resource.TestCheckResourceAttr(resourceName, "notifications.1.notify_when", "quality_check_failed"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryIncremental(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_incremental"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/incremental.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_incremental"),
					resource.TestCheckResourceAttr(resourceName, "write_disposition", "incremental"),
					resource.TestCheckResourceAttr(resourceName, "merge_keys.0", "id"),
					resource.TestCheckResourceAttr(resourceName, "on_matched_action", "upsert"),
					resource.TestCheckResourceAttr(resourceName, "schema_evolution_mode", "detect_only"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_column", "updated_at"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_column_type", "TIMESTAMP"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_timezone", "Asia/Tokyo"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_from", "3"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_to", "0"),
					resource.TestCheckResourceAttr(resourceName, "lookback_period_unit", "days"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_enabled", "false"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryQualityCheck(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_quality_check"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/quality_check/create.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_quality_check"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_on_violation", "warn"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_column", "updated_at"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_column_type", "TIMESTAMP"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_timezone", "Asia/Tokyo"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_from", "3"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_to", "0"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_lookback_period_unit", "days"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.0.check_type", "not_null"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.0.column_names.0", "id"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.1.check_type", "composite_unique"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.1.column_names.1", "updated_at"),
					resource.TestCheckResourceAttr(resourceName, "notifications.0.notify_when", "quality_check_failed"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					// The query attribute is trimmed and set in state, so different from the resource config.
					"query",
				},
			},
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/quality_check/update.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "quality_check_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "quality_check_on_violation", "fail"),
					resource.TestCheckNoResourceAttr(resourceName, "quality_check_lookback_period_column"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.0.check_type", "unique"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.0.column_names.0", "email"),
					resource.TestCheckResourceAttr(resourceName, "quality_checks.1.check_type", "not_null"),
				),
			},
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/quality_check/disable.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "quality_check_enabled", "false"),
					resource.TestCheckNoResourceAttr(resourceName, "quality_check_on_violation"),
					resource.TestCheckNoResourceAttr(resourceName, "quality_checks.#"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigquerySCDType2(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_scd_type_2"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/scd_type_2.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_scd_type_2"),
					resource.TestCheckResourceAttr(resourceName, "write_disposition", "scd_type_2"),
					resource.TestCheckResourceAttr(resourceName, "merge_keys.0", "id"),
					resource.TestCheckResourceAttr(resourceName, "incremental_column", "updated_at"),
					resource.TestCheckResourceAttr(resourceName, "schema_evolution_mode", "detect_only"),
					resource.TestCheckResourceAttr(resourceName, "valid_from_column", "trocco_valid_from"),
					resource.TestCheckResourceAttr(resourceName, "valid_to_column", "trocco_valid_to"),
					resource.TestCheckResourceAttr(resourceName, "is_current_column", "trocco_is_current"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryDescriptions(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_descriptions"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// table_description and column_descriptions are not available in query mode.
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/descriptions/query_mode_invalid.tf"),
				ExpectError: regexp.MustCompile("table_description is only available in insert query mode"),
			},
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/descriptions/create.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_descriptions"),
					resource.TestCheckResourceAttr(resourceName, "table_description", "Table description"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.0.name", "id"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.0.description", "Primary key"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.1.name", "name"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.1.description", "Name of the record"),
				),
			},
			// Updating the descriptions should replace them while preserving the
			// configured ordering.
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/descriptions/update.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "table_description", "Updated table description"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.0.name", "name"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.0.description", "Updated name description"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.1.name", "id"),
					resource.TestCheckResourceAttr(resourceName, "column_descriptions.1.description", "Primary key"),
				),
			},
			// Removing the attributes from the config should clear them on the server.
			{
				Config: providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/descriptions/remove.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "table_description"),
					resource.TestCheckNoResourceAttr(resourceName, "column_descriptions"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryTruncateWriteDisposition(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Test case: write_disposition is "truncate" and before_load is set (should fail)
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/truncate_with_before_load.tf"),
				ExpectError: regexp.MustCompile("before_load is only available in insert query mode"),
			},
			{
				// Test case: write_disposition is "truncate" and before_load is not set (should pass)
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/truncate_without_before_load.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("trocco_bigquery_datamart_definition.test_truncate_without_before_load", "name", "test_truncate_without_before_load"),
					resource.TestCheckResourceAttr("trocco_bigquery_datamart_definition.test_truncate_without_before_load", "write_disposition", "truncate"),
				),
			},
		},
	})
}

func TestAccDatamartDefinitionResourceForBigqueryLocation(t *testing.T) {
	resourceName := "trocco_bigquery_datamart_definition.test_location"
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// location is not available in insert query mode. The API drops it on save, which makes
			// apply fail with an inconsistent result instead of a readable error.
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/location/insert_query_mode_invalid.tf"),
				ExpectError: regexp.MustCompile("location is only available in query query mode"),
			},
			{
				Config:      providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/location/query_query_mode.tf"),
				ExpectError: nil,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "test_location"),
					resource.TestCheckResourceAttr(resourceName, "query_mode", "query"),
					resource.TestCheckResourceAttr(resourceName, "location", "asia-northeast1"),
				),
			},
		},
	})
}

// The API drops the attributes that belong to insert mode when the query mode is
// query, so setting one has to be refused at plan time rather than ending the
// apply with an inconsistent result.
func TestAccDatamartDefinitionResourceForBigqueryQueryModeInsertOnlyAttributes(t *testing.T) {
	config := providerConfig + LoadTextFile("testdata/bigquery_datamart_definition/query_mode/insert_only_attributes.tf")
	for _, attribute := range []string{
		"destination_dataset",
		"destination_table",
		"write_disposition",
		"clustering_fields",
	} {
		t.Run(attribute, func(t *testing.T) {
			resource.ParallelTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      config,
						ExpectError: regexp.MustCompile(attribute + ` is only available in insert query mode`),
					},
				},
			})
		})
	}
}
