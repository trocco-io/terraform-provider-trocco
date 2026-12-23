resource "trocco_connection" "salesforce_user_password_test" {
  connection_type = "salesforce"

  name           = "salesforce user password test"
  auth_method    = "user_password"
  auth_end_point = "https://login.salesforce.com/services/Soap/u/"
  user_name      = "salesforce@example.com"
  security_token = "token"
}
