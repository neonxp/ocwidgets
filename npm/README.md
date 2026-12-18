# ocwidgets

MCP server that renders interactive widgets right in the chat (MCP Apps): charts, live dashboards, maps, timelines, heatmaps, gauges, funnels, steppers, JSON canvases.

The postinstall script downloads the platform binary from the project releases and verifies its sha256. No runtime dependencies.

## Use

```sh
npx -y ocwidgets
```

Connect in an MCP client (OpenCode `opencode.json`):

```json
{
  "mcp": {
    "widgets": {
      "type": "local",
      "command": ["npx", "-y", "ocwidgets"]
    }
  }
}
```

Listed in the [official MCP Registry](https://registry.modelcontextprotocol.io) as `io.github.neonxp/ocwidgets`.

## Documentation

README, install script, screenshots: [gitrepo.ru/neonxp/ocwidgets](https://gitrepo.ru/neonxp/ocwidgets) (GitHub mirror: [neonxp/ocwidgets](https://github.com/neonxp/ocwidgets)).

## License

GPL-3.0-only
