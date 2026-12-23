# A Salesforce connection that authenticates with OAuth is set up on the TROCCO
# screen and brought under Terraform with import, so neither the credential nor
# the authentication endpoint is written here. Creating one is refused.
resource "trocco_connection" "salesforce_oauth_test" {
  connection_type = "salesforce"

  name        = "salesforce oauth test"
  auth_method = "oauth"
}
