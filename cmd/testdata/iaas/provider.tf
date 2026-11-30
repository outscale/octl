terraform {
  required_providers {
    outscale = {
      source  = "outscale/outscale"
      version = "1.9.0"
    }
  }
}

provider "outscale" {
}
