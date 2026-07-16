terraform {
  required_providers {
    jellyfin = {
      source = "jkossis/jellyfin"
    }
  }
}

provider "jellyfin" {
  endpoint = "https://your-jellyfin-server.com"
  username = "your-username"
  password = "your-password"
}
