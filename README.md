# Terraform Provider: idna

Converts internationalized domain names (IDN) between Unicode and the ASCII form used in DNS, so a configuration can say `münchen.de` where an API expects `xn--mnchen-3ya.de`:

```hcl
terraform {
  required_version = ">= 1.8.0"
  required_providers {
    idna = {
      source  = "5xxeu/idna"
      version = "~> 0.1.0"
    }
  }
}

locals {
  zone = provider::idna::to_ascii("münchen.de")       # "xn--mnchen-3ya.de"
  name = provider::idna::to_unicode("xn--bcher-kva")  # "bücher"
}
```

The provider has only [provider-defined functions](https://developer.hashicorp.com/terraform/plugin/framework/functions) (Terraform 1.8 or later, OpenTofu 1.7.2 or later): no configuration, resources or data sources, and no network access.

With OpenTofu, set `required_version = ">= 1.7.2"`. The provider is not in the [OpenTofu Registry](https://search.opentofu.org/) yet, so `tofu init` does not find `5xxeu/idna` there. OpenTofu 1.7.0 and 1.7.1 fail on a function call with a value that is not known at plan.

## Functions

| Function | Result |
|----------|--------|
| `to_ascii(name)` | The ASCII form: `münchen.de` is `xn--mnchen-3ya.de`, `MÜNCHEN.DE` too |
| `to_unicode(name)` | The Unicode form: `xn--mnchen-3ya.de` is `münchen.de` |

Both take a domain name or a name in a zone: `münchen.de`, `www.bücher`, `_acme-challenge.münchen.de`, `*.münchen.de`, `münchen.de.` (fully qualified) or `@` (the zone apex). See [docs/functions](docs/functions).

## Rules

- Internationalized labels (with characters outside ASCII, or `xn--` labels) follow [UTS #46](https://www.unicode.org/reports/tr46/) with nontransitional processing, like browsers: they are mapped (lower case, compatibility characters such as `ﬁ` to `fi`) and checked (IDNA 2008 contexts, bidi rule, hyphens, Punycode). An `xn--` label with characters outside ASCII is rejected, not decoded. Hyphens are not allowed at the start, at the end, or as both the third and fourth character (`é--a` is fine, `éa--b` is not). `ß` stays `ß` (`faß.de` is `xn--fa-hia.de`), as registries handle it today.
- The bidi rule (RFC 5893) looks at the whole name: when any label is right-to-left, every internationalized label must satisfy it (`1é.שלום` fails, `1é.com` does not).
- ASCII labels are checked as DNS labels, not by the IDNA rules, and only lower-cased: labels with `_` (`_dmarc`, `_sip._tcp`), `--` inside (`ab--cd`), also next to a right-to-left label (`_acme-challenge.שלום.com`). A `*` wildcard as the leftmost label, `@` and a trailing dot are kept, and `。`, `．`, `｡` count as dots, as in UTS #46.
- The result is checked as a DNS name: labels of 1 to 63 characters and at most 253 in total in ASCII (a short Unicode label can be long in Punycode), Punycode labels of letters, digits and `-`, other labels of letters, digits, `_` and `-`.
- A name that is not valid fails at `plan` (a name known only after apply, such as an attribute of a new resource, fails during `apply`) with the position of the label and the reason, for example `label 1 of 2: the label has characters that are not allowed in a DNS name`. The message never contains the name, which may be a sensitive value; Terraform shows a non-sensitive argument next to it.
- UTS #46 accepts some symbols that IDNA 2008 registries refuse, such as emoji (`😀.de` is `xn--e28h.de`), as browsers do. Whether a registry accepts a name is up to the registry.

The conversion uses [golang.org/x/net/idna](https://pkg.go.dev/golang.org/x/net/idna).

## Limitations

- The result is normalized: letters are lower-cased, compatibility characters are mapped, and `。`, `．`, `｡` become `.`. It is not always the input in another encoding.
- Different inputs can give the same result: `bücher`, `BÜCHER` and `xn--bcher-kva` are all `xn--bcher-kva`. As keys of `for_each` or of a map they collide, and Terraform fails on the duplicate key.
- The check is for names in DNS, not for host names: `_` labels, `*` and `ab--cd` are accepted. A registry or a certificate authority can be stricter.
- A new version of the provider can reject or convert a name differently (see [CHANGELOG.md](CHANGELOG.md)). When names are resource keys, check the plan after an upgrade.

## With ezdns

[ezdns](https://registry.terraform.io/modules/5xxeu/ezdns/cloudflare) expects internationalized names in Punycode, as the Cloudflare API does. Its `idna` submodule (Terraform 1.9 or later) takes them in Unicode and converts them with this provider, also in record contents; see its [recipe](https://github.com/5xxeu/terraform-cloudflare-ezdns/blob/main/docs/recipes.md#internationalized-names):

```hcl
module "dns" {
  source  = "5xxeu/ezdns/cloudflare//modules/dns/idna"
  version = "~> 3.2"

  zone_id   = var.zone_id
  zone_name = "münchen.de"
  records = {
    "bücher" = { A = [{ content = "192.0.2.1" }] }
  }
}
```

Record keys in the state then contain the ASCII form (`xn--bcher-kva A 192.0.2.1`), the same as if the names were written in Punycode.

## Development

```sh
go test ./...        # unit tests and the functions through Terraform (terraform in PATH, 1.8 or later)
go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.25.0 generate --provider-name idna
```

To try a local build, point Terraform at it with `dev_overrides` in the [CLI configuration](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers).

## License

[MIT](LICENSE)
