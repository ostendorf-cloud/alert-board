# terraform-provider-alertboard

An OpenTofu provider that manages the sources, Heartbeats and Telegram channels of an [Alert Board](https://github.com/ostendorf-cloud/alert-board) organization. It imports existing ones and keeps every secret out of the state.

## 🚧 Status

The provider is built in the directory `terraform-provider-alertboard/` of the repository `alert-board` and moves to a repository of its own. No registry lists it yet, so you build it into a directory that OpenTofu reads as a mirror.

## 📦 Install

You need OpenTofu 1.11 or newer, [mise](https://mise.jdx.dev) and Task.

1. Clone the repository `alert-board` and run `task setup` in it.
2. Build the provider. The directory of the mirror has to be an absolute path.

   ```sh
   task install:provider MIRROR="$HOME/.local/share/tofu-mirror" VERSION=0.0.1
   ```

3. Name the mirror in the file `~/.tofurc`, with your own home directory. OpenTofu then takes this provider from the mirror and every other one from its registry.

   ```hcl
   provider_installation {
     filesystem_mirror {
       path    = "/home/you/.local/share/tofu-mirror"
       include = ["registry.opentofu.org/ostendorf-cloud/alertboard"]
     }
     direct {
       exclude = ["registry.opentofu.org/ostendorf-cloud/alertboard"]
     }
   }
   ```

Raise `VERSION` for each later build. `.terraform.lock.hcl` holds the checksum of a version, so `tofu init` refuses another build with the same number.

## 🚀 Quick start

Set the token in the environment. It needs the scope `manage`.

```sh
export ALERTBOARD_TOKEN=abr_replace-me
export TF_VAR_source_token="abs_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
```

Put the [provider block](examples/provider/provider.tf) with your address and organization and the [source](examples/resources/alertboard_source/resource.tf) into a directory. Run `tofu init` and `tofu apply` there. A second `tofu plan` shows no change.

## 📚 Documentation

- [Provider](docs/index.md)
- Resources: [source](docs/resources/source.md), [Heartbeat](docs/resources/heartbeat.md), [channel](docs/resources/channel.md)
- Data sources: [source](docs/data-sources/source.md), [Heartbeat](docs/data-sources/heartbeat.md), [channel](docs/data-sources/channel.md)

## 🛠️ Development

`go test ./...` runs the unit tests. The acceptance tests in `internal/provider` need a running Alert Board and these variables:

| Variable | Content |
|---|---|
| `TF_ACC` | `1` |
| `TF_ACC_TERRAFORM_PATH` | Path of `tofu` |
| `TF_ACC_PROVIDER_HOST` | `registry.opentofu.org` |
| `TF_ACC_PROVIDER_NAMESPACE` | `ostendorf-cloud` |
| `ALERTBOARD_ENDPOINT`, `ALERTBOARD_TOKEN`, `ALERTBOARD_ORGANIZATION_ID` | The settings of the provider. Use an organization for tests only. |
| `ALERTBOARD_TEST_DUPLICATE_NAME` | A name that two sources, two Heartbeats and two channels have. Create them in the web app, because a token cannot use a name twice. |

In `alert-board`, `task check:provider-acceptance` starts a server and sets all of them.

`internal/client/client.gen.go` is generated from the OpenAPI file of Alert Board with `oapi-codegen.yaml`. Never edit it.

## 📄 License

[Apache License 2.0](LICENSE).
