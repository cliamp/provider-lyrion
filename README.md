# Lyrion for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `lyrion.wasm`.

You install plugins at your own risk. Review the source and permissions before you approve a plugin.

```sh
cliamp plugins install cliamp/provider-lyrion
cliamp setup lyrion
cliamp --provider lyrion
```

Set `url` to the Lyrion Music Server base URL. Set `user` and `password` if your server requires them. Set `show_unplayable` to `true` to include remote tracks. Search tracks and browse saved playlists, albums and artists.

For a local server, add its literal IP and port to `[plugins] allowed_private_addresses` in `config.toml`. For example:

```toml
[plugins]
allowed_private_addresses = ["127.0.0.1:9000"]
```

## Configuration

Open `cliamp setup` and select **Lyrion** under **Provider Plugins**. Press `Ctrl+S` to save. Press `p` to open the provider or `d` to make it your startup source.

Use `[plugins.lyrion]` in `config.toml` for ordinary settings. `cliamp setup lyrion` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `url` | Plugin config |
| `user` | Plugin config |
| `password` | Credential store |
| `show_unplayable` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./lyrion.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update lyrion`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
