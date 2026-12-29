<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/header-dark.svg">
  <img src=".github/header-light.svg" alt="helix-data" height="140">
</picture>

Minecraft: Bedrock Edition game data for Helix

[![Minecraft](https://img.shields.io/badge/minecraft-1.26.70-black)](https://helixbedrock.com/progress/)
[![License](https://img.shields.io/badge/license-noncommercial-orange)](LICENSE)
[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

</div>

Blocks, items, entities, loot, recipes and world generation, read from the official server and never written by
hand, with the tools that read them.

```shell
go get github.com/helix-bedrock/helix-data
```

```go
fsys := data.Files() // every file of the current version
```

## More

- [Packages, and updating the data for a new Minecraft version](docs/README.md)
- [What each file holds](STATUS.md)
- [Contributing](https://github.com/helix-bedrock/.github/blob/main/CONTRIBUTING.md) and [AI policy](https://github.com/helix-bedrock/.github/blob/main/AI_POLICY.md)

## License

Free for noncommercial use: run servers with it, even ones that make money, and sell your own plugins, but
never sell Helix itself. See [LICENSE](LICENSE), the [extra permissions](ADDITIONAL-PERMISSIONS.md) and
[NOTICE.md](NOTICE.md). Not an official Minecraft product; not approved by or associated with Mojang or
Microsoft.

The game data files belong to Mojang and are not covered by this license; see [CREDITS.md](CREDITS.md).
