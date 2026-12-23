---
page_title: "trocco_connection Resource - trocco"
subcategory: ""
description: |-
  Provides a TROCCO connection resource.
---

# trocco_connection (Resource)

Provides a TROCCO connection resource.

## Example Usage

### Bigquery

```terraform
resource "trocco_connection" "bigquery" {
  connection_type = "bigquery"

  name        = "BigQuery Example"
  description = "This is a BigQuery connection example"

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


resource "trocco_connection" "bigquery_wif" {
  connection_type = "bigquery"
  name            = "BigQuery with WIF"
  description     = "BigQuery connection using Workload Identity Federation authentication"

  # WIF authentication configuration
  project_id                          = "example"
  is_workload_identity_federation     = true
  workload_identity_federation_config = <<JSON
{
  "type": "external_account",
  "audience": "//iam.googleapis.com/projects/123456789/locations/global/workloadIdentityPools/aws-pool/providers/aws-provider",
  "service_account_impersonation_url": "https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/sa-bigquery@my-gcp-project.iam.gserviceaccount.com:generateAccessToken",
  "subject_token_type": "urn:ietf:params:aws:token-type:aws4_request",
  "token_url": "https://sts.googleapis.com/v1/token",
  "credential_source": {
    "environment_id": "aws1",
    "regional_cred_verification_url": "https://sts.ap-northeast-1.amazonaws.com?Action=GetCallerIdentity&Version=2011-06-15"
  }
}
JSON
}
```

### Snowflake

```terraform
resource "trocco_connection" "snowflake" {
  connection_type = "snowflake"

  name        = "Snowflake Example"
  description = "This is a Snowflake connection example"

  host        = "exmaple.snowflakecomputing.com"
  auth_method = "user_password"
  user_name   = "<User Name>"
  password    = "<Password>"
}
```

### Google Cloud Storage(GCS)

```terraform
resource "trocco_connection" "gcs" {
  connection_type = "gcs"

  name        = "GCS Example"
  description = "This is a Google Cloud Storage(GCS) connection example"

  project_id               = "example-project-id"
  service_account_json_key = <<JSON
  {
    "type": "service_account",
    "project_id": "example-project-id",
    "private_key_id": "example-private-key-id",
    "private_key":"-----BEGIN PRIVATE KEY-----\n..."
  }
  JSON
  service_account_email    = "joe@example-project.iam.gserviceaccount.com"
  application_name         = "example-application-name"
}
```

### Google Sheets

```terraform
resource "trocco_connection" "google_spreadsheets" {
  connection_type = "google_spreadsheets"
  name            = "Google Sheets Example"
  description     = "This is a Google Sheets connection example"

  service_account_json_key = <<JSON
  {
    "type": "service_account",
    "project_id": "example-project-id",
    "private_key_id": "example-private-key-id",
    "private_key":"-----BEGIN PRIVATE KEY-----\n..."
  }
  JSON
}
```

### MySQL

```terraform
resource "trocco_connection" "mysql" {
  connection_type = "mysql"
  name            = "MySQL Example"
  description     = "This is a MySQL connection example"
  host            = "db.example.com"
  port            = 65535
  user_name       = "root"
  password        = "password"
  ssl = {
    ca   = <<-SSL_CA
      -----BEGIN PRIVATE KEY-----
      ...SSL CA...
      -----END PRIVATE KEY-----
    SSL_CA
    cert = <<-SSL_CERT
      -----BEGIN CERTIFICATE-----
      ...SSL CRT...
      -----END CERTIFICATE-----
    SSL_CERT
    key  = <<-SSL_KEY
      -----BEGIN PRIVATE KEY-----
      ...SSL KEY...
      -----END PRIVATE KEY-----
    SSL_KEY
  }
  gateway = {
    host           = "gateway.example.com"
    port           = 1234
    user_name      = "gateway-joe"
    password       = "gateway-joepass"
    key            = <<-GATEWAY_KEY
      -----BEGIN PRIVATE KEY-----
      ... GATEWAY KEY...
      -----END PRIVATE KEY-----
    GATEWAY_KEY
    key_passphrase = "sample_passphrase"
  }
  resource_group_id = 1
}
```

### Salesforce

```terraform
resource "trocco_connection" "salesforce" {
  connection_type = "salesforce"

  name        = "Salesforce Example"
  description = "This is a Salesforce connection example"

  auth_method    = "user_password"
  user_name      = "<User Name>"
  password       = "<Password>"
  security_token = "<Security Token>"
  auth_end_point = "https://login.salesforce.com/services/Soap/u/"
}
```

### S3

```terraform
resource "trocco_connection" "s3" {
  connection_type = "s3"

  name        = "S3 Example"
  description = "This is a AWS S3 connection example"

  aws_auth_type = "iam_user"
  aws_iam_user = {
    access_key_id     = "YOUR_ACCESS_KEY_ID"
    secret_access_key = "YOUR_SECRET_ACCESS_KEY"
  }
}

resource "trocco_connection" "s3_with_assume_role" {
  connection_type = "s3"

  name        = "S3 Example"
  description = "This is a AWS S3 connection example"

  aws_auth_type = "assume_role"
  aws_assume_role = {
    account_id = "123456789012"
    role_name  = "YOUR_ROLE_NAME"
  }
}
```

### PostgreSQL

```terraform
resource "trocco_connection" "postgresql" {
  connection_type = "postgresql"
  name            = "PostgreSQL Example"
  description     = "This is a PostgreSQL connection example"
  host            = "db.example.com"
  port            = 5432
  user_name       = "root"
  password        = "password"
  driver          = "postgresql_42_5_1"
  ssl = {
    ca       = <<-SSL_CA
      -----BEGIN PRIVATE KEY-----
      ...SSL CA...
      -----END PRIVATE KEY-----
    SSL_CA
    cert     = <<-SSL_CERT
      -----BEGIN CERTIFICATE-----
      ...SSL CRT...
      -----END CERTIFICATE-----
    SSL_CERT
    key      = <<-SSL_KEY
      -----BEGIN PRIVATE KEY-----
      ...SSL KEY...
      -----END PRIVATE KEY-----
    SSL_KEY
    ssl_mode = "require"
  }
  gateway = {
    host           = "gateway.example.com"
    port           = 1234
    user_name      = "gateway-joe"
    password       = "gateway-joepass"
    key            = <<-GATEWAY_KEY
      -----BEGIN PRIVATE KEY-----
      ... GATEWAY KEY...
      -----END PRIVATE KEY-----
    GATEWAY_KEY
    key_passphrase = "sample_passphrase"
  }
  resource_group_id = 1
}
```

### Google Analytics4

```terraform
resource "trocco_connection" "google_analytics4" {
  connection_type   = "google_analytics4"
  name              = "Google Analytics4 Example"
  description       = "This is a Google Analytics4 connection example"
  resource_group_id = 1

  service_account_json_key = <<JSON
  {
    "type": "service_account",
    "project_id": "example-project-id",
    "private_key_id": "example-private-key-id",
    "private_key":"-----BEGIN PRIVATE KEY-----\n..."
  }
  JSON
}
```

### Kintone

```terraform
# login_method: token
resource "trocco_connection" "kintone_login_method_token" {
  connection_type     = "kintone"
  name                = "Kintone Example"
  description         = "This is a Kintone connection example"
  resource_group_id   = 1
  domain              = "test_domain"
  login_method        = "token"
  token               = "token"
  username            = nil
  password            = nil
  basic_auth_username = "basic_auth_username"
  basic_auth_password = "basic_auth_password"
}

# login_method: username_and_password
resource "trocco_connection" "kintone_login_method_username_and_password" {
  connection_type     = "kintone"
  name                = "Kintone Example"
  description         = "This is a Kintone connection example"
  resource_group_id   = 1
  domain              = "test_domain"
  login_method        = "username_and_password"
  token               = ""
  username            = "username"
  password            = "password"
  basic_auth_username = "basic_auth_username"
  basic_auth_password = "basic_auth_password"
}

# Secure access with a client certificate (PFX).
# Use the secure access domain (<subdomain>.s.cybozu.com) when client_certificate is set.
resource "trocco_connection" "kintone_client_certificate" {
  connection_type             = "kintone"
  name                        = "Kintone Example"
  description                 = "This is a Kintone connection example"
  resource_group_id           = 1
  domain                      = "subdomain.s.cybozu.com"
  login_method                = "username_and_password"
  username                    = "username"
  password                    = "password"
  client_certificate          = filebase64("client.pfx")
  client_certificate_password = "pfx_password"
}
```

### Databricks

```terraform
resource "trocco_connection" "databricks_pat" {
  connection_type = "databricks"

  name                  = "Databricks Example with PAT Auth"
  description           = "This is a Databricks connection example"
  server_hostname       = "example.databricks.com"
  http_path             = "/sql/1.0/warehouses/xxxx-xxxx-xxxx-xxxx"
  auth_type             = "pat"
  personal_access_token = "dapiXXXXXXXXXXXXXXXXXXXX"
}

resource "trocco_connection" "databricks_oauth2" {
  connection_type = "databricks"

  name                 = "Databricks Example with OAuth2"
  description          = "This is a Databricks connection example using OAuth2"
  server_hostname      = "example.databricks.com"
  http_path            = "/sql/1.0/warehouses/xxxx-xxxx-xxxx-xxxx"
  auth_type            = "oauth-m2m"
  oauth2_client_id     = "your-oauth2-client-id"
  oauth2_client_secret = "your-oauth2-client-secret"
}
```

### Google Drive

```terraform
resource "trocco_connection" "google_drive" {
  connection_type = "google_drive"
  name            = "Google Drive Example"
  description     = "This is a Google Drive connection example"

  service_account_json_key = <<JSON
  {
    "type": "service_account",
    "project_id": "example-project-id",
    "private_key_id": "example-private-key-id",
    "private_key":"-----BEGIN PRIVATE KEY-----\n..."
  }
  JSON
}
```

### Custom Connector

```terraform
resource "trocco_connection" "custom_connector_api_key" {
  connection_type = "custom_connector"

  name                = "Custom Connector Example with API Key Auth"
  description         = "This is a Custom Connector connection example"
  custom_connector_id = 1
  api_key             = "your-api-key"
}

resource "trocco_connection" "custom_connector_oauth2" {
  connection_type = "custom_connector"

  name                 = "Custom Connector Example with OAuth2"
  description          = "This is a Custom Connector connection example using OAuth2"
  custom_connector_id  = 2
  oauth2_client_id     = "your-oauth2-client-id"
  oauth2_client_secret = "your-oauth2-client-secret"
  scopes               = ["read", "write"]
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `connection_type` (String) The type of the connection. It must be one of `bigquery`, `snowflake`, `gcs`, `google_spreadsheets`, `mysql`, `salesforce`, `s3`, `postgresql`, `sqlserver`, `google_analytics4`, `kintone`, `sftp`, `databricks`, `mongodb`, `google_drive`, `redshift`, `oracle`, `marketo`, `pagerduty`, `custom_connector`.
- `name` (String) The name of the connection.

### Optional

- `account_id` (String) Marketo: Marketo account identifier.
- `api_key` (String, Sensitive) API Key
- `api_max_call_count` (Number) Marketo: API call limit. Default is 1000.
- `application_name` (String) GCS: Application name.
- `auth_end_point` (String) Salesforce: Authentication endpoint. It is required when `auth_method` is `user_password`, and is not accepted for `oauth` or `oauth_eca`, for which the API reports it as null.
- `auth_method` (String) Snowflake: The authentication method for the Snowflake user. It must be one of `key_pair` or `user_password`. MongoDB: The authentication method. It must be one of `auto`, `mongodb-cr`, or `scram-sha-1`. Salesforce: The authentication method. It must be one of `user_password`, `oauth` or `oauth_eca`. A connection authenticating with `oauth` or `oauth_eca` can only be created on the TROCCO screen, and is brought under Terraform with import.
- `auth_source` (String) MongoDB: Authentication database name.
- `auth_type` (String) Databricks: The Auth Type for the Databricks connection. It must be one of `pat` or `oauth-m2m`. Custom Connector: read-only, reflects the auth type (`api_key` or `oauth2`) of the referenced custom connector definition.
- `aws_access_key_id` (String) Redshift: AWS access key ID.
- `aws_assume_role` (Attributes) S3: AssumeRole configuration. (see [below for nested schema](#nestedatt--aws_assume_role))
- `aws_auth_type` (String) S3: The authentication type for the S3 connection. It must be one of `iam_user` or `assume_role`.
- `aws_iam_user` (Attributes) S3: IAM User configuration. (see [below for nested schema](#nestedatt--aws_iam_user))
- `aws_privatelink_enabled` (Boolean) SFTP, Redshift, Oracle: Whether AWS PrivateLink is enabled. Default is false.
- `aws_secret_access_key` (String, Sensitive) Redshift: AWS secret access key.
- `basic_auth_password` (String, Sensitive) Kintone: Basic Auth Password
- `basic_auth_username` (String) Kintone: Basic Auth Username
- `client_certificate` (String, Sensitive) Kintone: The client certificate as a base64-encoded PFX file, used to connect through kintone secure access.
- `client_certificate_password` (String, Sensitive) Kintone: The password of the PFX file. Requires `client_certificate`.
- `client_id` (String) Marketo: Marketo REST API client ID.
- `client_secret` (String, Sensitive) Marketo: Marketo REST API client secret.
- `connection_string_format` (String) MongoDB: Connection string format. It must be one of `standard` or `dns_seed_list`. Default is `standard`.
- `custom_connector_id` (Number) Custom Connector: The ID of the custom connector definition (`trocco_custom_connector_input`/`trocco_custom_connector_output`) to use. Required when `connection_type` is `custom_connector`. Changing this value forces recreation of the connection.
- `description` (String) The description of the connection.
- `domain` (String) Kintone: Domain.
- `driver` (String) Snowflake, MySQL, PostgreSQL, SQL Server, Oracle: The name of a Database driver.
  - MySQL: null, mysql_connector_java_5_1_49
  - Snowflake: null, snowflake_jdbc_3_14_2, snowflake_jdbc_3_17_0, snowflake_jdbc_3_24_2, snowflake_jdbc_4_4_1
  - PostgreSQL: postgresql_42_5_1, postgresql_42_7_4, postgresql_9_4_1205_jdbc41
  - SQL Server: ms_sqlserver_jdbc_driver_8_2, ms_sqlserver_jdbc_driver_12_6, ms_sqlserver_jdbc_driver_13_4, jtds_driver_1_3_1
  - Oracle: 12c-ojdbc7.jar, 19c-ojdbc8.jar, 26ai-ojdbc8.jar (required for Oracle)
- `gateway` (Attributes) MySQL, PostgreSQL, SQL Server, MongoDB, Redshift: Whether to connect via SSH (see [below for nested schema](#nestedatt--gateway))
- `host` (String) Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The host of a (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) account.
- `http_path` (String) Databricks: The HTTP Path for the Databricks connection.
- `is_workload_identity_federation` (Boolean) BigQuery: Whether the connection uses Workload Identity Federation authentication. Set to `true` for WIF, `false` for Service Account authentication.
- `login_method` (String) Kintone: Login Method
- `oauth2_client_id` (String) Databricks, Custom Connector: The OAuth2 Client ID for the connection.
- `oauth2_client_secret` (String, Sensitive) Databricks, Custom Connector: The OAuth2 Client Secret for the connection.
- `password` (String, Sensitive) Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The password for the (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) user.
- `personal_access_token` (String, Sensitive) Databricks: The Personal Access Token for the Databricks connection.
- `port` (Number) MySQL, PostgreSQL, SQL Server, MongoDB, Redshift: The port of the (MySQL, PostgreSQL, SQL Server, MongoDB, Redshift) server.
- `private_key` (String, Sensitive) Snowflake: A private key for the Snowflake user.
- `project_id` (String) BigQuery, GCS: A GCP project ID.
- `read_preference` (String) MongoDB: Read preference. It must be one of `primary`, `primaryPreferred`, `secondary`, `secondaryPreferred`, or `nearest`. Default is `primary`.
- `read_preference_tags` (List of List of Object) MongoDB: Read preference tag sets. A two-dimensional array where each element is a list of objects with `key` and `value` attributes.
- `replica_set` (String) MongoDB: Replica set name. Recommended when `read_preference` is not `primary`.
- `resource_group_id` (Number) The ID of the resource group the connection belongs to.
- `role` (String) Snowflake: A role attached to the Snowflake user.
- `scopes` (List of String) Custom Connector: OAuth2 scopes. When specified on update, this fully replaces the existing scope list; omitting it keeps the scopes stored on the server. Computed because the server always returns a (possibly empty) list for an `oauth2` definition, which would otherwise conflict with an unset configuration.
- `secret_key` (String, Sensitive) SFTP: RSA private key for authentication.
- `secret_key_passphrase` (String, Sensitive) SFTP: Passphrase for the RSA private key.
- `security_token` (String, Sensitive) Salesforce: Security token.
- `server_hostname` (String) Databricks: The host of a (Databricks) account.
- `service_account_email` (String, Sensitive) GCS: A GCP service account email.
- `service_account_json_key` (String, Sensitive) BigQuery, Google Sheets, Google Analytics4, Google Drive: A GCP service account key.
- `ssh_tunnel_id` (Number) SFTP, Redshift, Oracle: SSH tunnel ID. Required when aws_privatelink_enabled is true.
- `ssl` (Attributes) MySQL, PostgreSQL: SSL configuration. (see [below for nested schema](#nestedatt--ssl))
- `ssl_ca` (String, Sensitive) Oracle: SSL CA certificate. Write-only; the value is not returned by the API.
- `ssl_enabled` (Boolean) Redshift, SQL Server, Oracle: Whether SSL is enabled. Default is false.
- `strict_read_preference_tags` (Boolean) MongoDB: Whether to enable strict mode for read preference tag matching. Default is `false`.
- `tns_admin_ora` (String) Oracle: Contents of tnsnames.ora for TNS naming. If specified, `host`, `port` are ignored. Mutually exclusive with `host`/`port`.
- `token` (String, Sensitive) Kintone: Token.
- `user_directory_is_root` (Boolean) SFTP: Whether the user directory is root. Default is true.
- `user_name` (String) Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift: The name of a (Snowflake, PostgreSQL, SQL Server, MongoDB, Redshift) user.
- `username` (String) Kintone: The name of a user.
- `wallet_file` (String, Sensitive) Oracle: Oracle Wallet file (`cwallet.sso`) for Autonomous Database connection, base64-encoded. Write-only; use `has_wallet_file` to check if set.
- `windows_server` (Boolean) SFTP: Whether the server is a Windows server. Default is false.
- `workload_identity_federation_config` (String) BigQuery: The Workload Identity Federation configuration as a JSON string. Required when `is_workload_identity_federation` is true.

### Read-Only

- `authorized` (Boolean) Custom Connector: Whether the OAuth2 credentials have been verified through the authorization flow (read-only). A connection created through the API is always `false`, regardless of `grant_type`, since the API does not validate the credentials; completing the authorization flow in the TROCCO UI is what turns it `true`. Changing `oauth2_client_id` or `oauth2_client_secret` resets it to `false`. Null when the referenced custom connector definition uses `api_key` authentication (the concept does not apply).
- `client_certificate_enabled` (Boolean) Kintone: Whether a client certificate is registered (read-only). Derived from `client_certificate`; a diff means it was changed outside Terraform.
- `created_at` (String) The time the connection was created, as an ISO 8601 string in JST (UTC+9).
- `created_by` (Attributes) The user who created the connection. (see [below for nested schema](#nestedatt--created_by))
- `has_client_secret` (Boolean) Marketo: Whether a client secret is set (read-only).
- `has_wallet_file` (Boolean) Oracle: Whether a wallet file is set (read-only).
- `id` (Number) The ID of the connection.

<a id="nestedatt--aws_assume_role"></a>
### Nested Schema for `aws_assume_role`

Optional:

- `account_id` (String) S3: The account ID for the AssumeRole configuration.
- `role_name` (String) S3: The account role name for the AssumeRole configuration.


<a id="nestedatt--aws_iam_user"></a>
### Nested Schema for `aws_iam_user`

Optional:

- `access_key_id` (String) S3: The access key ID for the S3 connection.
- `secret_access_key` (String, Sensitive) S3: The secret access key for the S3 connection.


<a id="nestedatt--gateway"></a>
### Nested Schema for `gateway`

Optional:

- `host` (String, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB: SSH Host
- `key` (String, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB: SSH Private Key
- `key_passphrase` (String, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB: SSH Private Key Passphrase
- `password` (String, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB, Kintone: SSH Password
- `port` (Number, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB: SSH Port
- `user_name` (String, Sensitive) MySQL, PostgreSQL, SQL Server, MongoDB: SSH User


<a id="nestedatt--ssl"></a>
### Nested Schema for `ssl`

Optional:

- `ca` (String, Sensitive) MySQL, PostgreSQL: CA certificate
- `cert` (String, Sensitive) MySQL, PostgreSQL: Certificate (CRT file)
- `key` (String, Sensitive) MySQL, PostgreSQL: Key (KEY file)
- `ssl_mode` (String) PostgreSQL: SSL connection mode.


<a id="nestedatt--created_by"></a>
### Nested Schema for `created_by`

Read-Only:

- `email` (String) The email address of the user.
- `id` (Number) The ID of the user.




## Import

Import is supported using the following syntax:

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import trocco_connection (Resource). For example:

```terraform
import {
  id = "salesforce,1" # id should be <connection_type>,<id> format.
  to = trocco_connection.example
}
```

Using the [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import):

```shell
terraform import trocco_connection.example <connection_type>,<id>
```

### Note

Sensitive attributes such as `password`, `token`, `private_key`, `service_account_json_key`, `client_certificate`, and `client_certificate_password` are stored in plain text in the Terraform state. Marking an attribute as sensitive only masks it in CLI output. Protect the state accordingly, for example with a remote backend that encrypts it at rest and restricts access, and never commit state files to version control.

The TROCCO API does not return these values, so after `terraform import` they are empty until the configuration supplies them.
