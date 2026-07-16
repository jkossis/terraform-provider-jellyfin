# Terraform Provider for Jellyfin

A Terraform provider for managing [Jellyfin](https://jellyfin.org/) media server resources.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.24 (for building from source)

## Installation

The provider can be installed from the Terraform Registry:

```hcl
terraform {
  required_providers {
    jellyfin = {
      source = "jkossis/jellyfin"
    }
  }
}
```

## Usage

```hcl
provider "jellyfin" {
  endpoint = "http://localhost:8096"
  username = "your-username"
  password = "your-password"
}

# Create an API key
resource "jellyfin_api_key" "example" {
  app_name = "My Application"
}

# Look up an existing API key
data "jellyfin_api_key" "existing" {
  app_name = "Existing Application"
}
```

### Provider Configuration

The provider authenticates to Jellyfin with username and password credentials, then uses that session to manage API keys.

Configuration can be provided via:
- Provider configuration block (`endpoint`, `username`, and `password`)
- Environment variables (`JELLYFIN_ENDPOINT`, `JELLYFIN_USERNAME`, and `JELLYFIN_PASSWORD`)

When both are set, provider configuration values take precedence over environment variables. `password` is marked sensitive in Terraform state and plan output.

### API Key Safety

`jellyfin_api_key.id` is the non-sensitive numeric Jellyfin API key ID. The API key `access_token` remains sensitive, but Terraform state still contains it so the provider can delete the key using Jellyfin's token-based delete API. Protect and encrypt state appropriately; never use an access token as an import ID.

Import API keys with their numeric Jellyfin API key ID:

```shell
terraform import jellyfin_api_key.example 123
```

The `jellyfin_api_key` data source requires exactly one nonempty selector: `app_name` or the sensitive `access_token`.

## Resources

- `jellyfin_api_key` - Manages Jellyfin API keys

## Data Sources

- `jellyfin_api_key` - Retrieves information about existing API keys

## Building The Provider

1. Clone the repository
2. Enter the repository directory
3. Build the provider:

```shell
go build -o terraform-provider-jellyfin
```

## Developing the Provider

To generate or update documentation, run `make generate`.

To run the full suite of acceptance tests:

```shell
make testacc
```

Acceptance tests are skipped unless `TF_ACC` is set. They require a running Jellyfin instance and all provider environment variables:

```shell
export TF_ACC=1
export JELLYFIN_ENDPOINT="http://localhost:8096"
export JELLYFIN_USERNAME="your-username"
export JELLYFIN_PASSWORD="your-password"
make testacc
```

## License

MPL-2.0
