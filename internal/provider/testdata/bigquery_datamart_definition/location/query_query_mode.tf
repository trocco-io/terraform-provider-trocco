resource "trocco_connection" "my_conn_location" {
  connection_type = "bigquery"

  name        = "BigQuery Example Location"
  description = "This is a BigQuery connection example for location in query query mode"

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

resource "trocco_bigquery_datamart_definition" "test_location" {
  name                     = "test_location"
  is_runnable_concurrently = false
  bigquery_connection_id   = trocco_connection.my_conn_location.id
  query                    = <<SQL
    SELECT * FROM examples
  SQL
  query_mode               = "query"
  location                 = "asia-northeast1"
}
