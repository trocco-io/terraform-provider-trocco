resource "trocco_connection" "my_conn_location_invalid" {
  connection_type = "bigquery"

  name        = "BigQuery Example Location Invalid"
  description = "This is a BigQuery connection example for invalid location in insert query mode"

  project_id               = "example"
  service_account_json_key = <<JSON
  {
    "type": "service_account",
    "project_id": "example-project-id",
    "private_key_id": "example-private-key-id",
    "private_key":"-----BEGIN PRIVATE KEY-----\n..."
  }
  JSON
}

resource "trocco_bigquery_datamart_definition" "test_location_invalid" {
  name                     = "test_location_invalid"
  is_runnable_concurrently = false
  bigquery_connection_id   = trocco_connection.my_conn_location_invalid.id
  query                    = <<SQL
    SELECT * FROM examples
  SQL
  query_mode               = "insert"
  destination_dataset      = "test_dataset"
  destination_table        = "test_table"
  write_disposition        = "append"
  location                 = "asia-northeast1"
}
