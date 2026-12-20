terraform {
  required_providers {
    outscale = {
      source  = "outscale/outscale"
      version = "1.10.0"
    }
  }
}

provider "outscale" {
}
