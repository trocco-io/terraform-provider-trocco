resource "trocco_connection" "my_conn_query_mode_invalid" {
  connection_type = "bigquery"

  name        = "BigQuery Example Query Mode Invalid"
  description = "This is a BigQuery connection example for insert-only attributes in query mode"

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

resource "trocco_bigquery_datamart_definition" "test_query_mode_invalid" {
  name                     = "test_query_mode_invalid"
  is_runnable_concurrently = false
  bigquery_connection_id   = trocco_connection.my_conn_query_mode_invalid.id
  query                    = <<SQL
    SELECT * FROM examples
  SQL
  query_mode               = "query"

  destination_dataset = "test_dataset"
  destination_table   = "test_table"
  write_disposition   = "append"
  clustering_fields   = ["id"]
}
