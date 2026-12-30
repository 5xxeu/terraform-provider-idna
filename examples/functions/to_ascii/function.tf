# "xn--mnchen-3ya.de"
output "zone" {
  value = provider::idna::to_ascii("münchen.de")
}

# Names in a zone keep "_" labels, a leftmost "*", "@" and a trailing dot:
# "_acme-challenge.xn--bcher-kva", "*.xn--bcher-kva", "@"
output "names" {
  value = [for name in ["_acme-challenge.bücher", "*.bücher", "@"] : provider::idna::to_ascii(name)]
}

variable "zone_id" {
  type = string
}

# With the ezdns module (registry.terraform.io/modules/5xxeu/ezdns/cloudflare): its
# "idna" submodule (Terraform 1.9 or later) takes names in Unicode and converts them with
# this provider
module "dns" {
  source  = "5xxeu/ezdns/cloudflare//modules/dns/idna"
  version = "~> 3.2"

  zone_id   = var.zone_id
  zone_name = "münchen.de"
  records = {
    "bücher" = { A = [{ content = "192.0.2.1" }] }
  }
}
