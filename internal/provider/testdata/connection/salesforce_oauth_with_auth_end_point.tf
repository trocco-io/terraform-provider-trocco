# The API reports auth_end_point as null for a connection that authenticates
# with OAuth, so a value set here would never come back.
resource "trocco_connection" "salesforce_oauth_auth_end_point_test" {
  connection_type = "salesforce"

  name           = "salesforce oauth auth end point test"
  auth_method    = "oauth_eca"
  auth_end_point = "https://login.salesforce.com/services/Soap/u/"
}
