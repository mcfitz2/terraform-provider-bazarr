terraform {
  required_providers {
    bazarr = {
      source = "mcfitz2/bazarr"
    }
  }
}

# url and api_key can also come from BAZARR_URL and BAZARR_API_KEY.
provider "bazarr" {
  url     = "http://bazarr.bazarr.svc.cluster.local:6767"
  api_key = var.bazarr_api_key
}
