resource "trocco_connection" "salesforce_invalid_auth_method_test" {
  connection_type = "salesforce"

  name           = "salesforce invalid auth method test"
  auth_method    = "oauth2"
  auth_end_point = "https://login.salesforce.com/services/Soap/u/"
}
