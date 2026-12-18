# ocwidgets

[English](#english) · [Русский](#русский)

## English

An MCP server that renders interactive widgets right in the chat (MCP Apps): charts, live dashboards, maps, JSON canvases and more inside OpenCode. All assets are embedded into a single binary — no external dependencies.

### Install

Via npm (any OS/arch, requires Node.js 16+; the postinstall downloads the platform binary and verifies its sha256):

```sh
npm install -g ocwidgets
```

Or run without installing:

```sh
npx -y ocwidgets
```

Standalone script (no Node.js needed) — downloads the binary for your OS/arch, verifies its sha256 and installs it into `~/.local/bin`:

```sh
curl -fsSL https://gitrepo.ru/api/v1/repos/neonxp/ocwidgets/raw/HEAD/install.sh | sh
```

Via Go (requires Go 1.26+):

```sh
go install gitrepo.ru/neonxp/ocwidgets/cmd/ocwidgets@latest
```

### Connect in OpenCode

`opencode.json` (project or `~/.config/opencode/`):

```json
{
  "mcp": {
    "widgets": {
      "type": "local",
      "command": ["npx", "-y", "ocwidgets"],
      "enabled": true
    }
  }
}
```

If you installed the binary (script or `go install`), use `"command": ["ocwidgets"]` instead.

After a session restart the following tools appear: `widget_chart`, `widget_dashboard`, `widget_status`, `widget_bars`, `widget_timeline`, `widget_map`, `widget_heatmap`, `widget_gauge`, `widget_funnel`, `widget_stepper`, `widget_canvas`, `show_widget`, `fetch_json`, `list_templates`, `render_template`.

Widget UI text follows the host/system locale (Russian or English).

### MCP Registry & marketplaces

The package is published to npm as [`ocwidgets`](https://www.npmjs.com/package/ocwidgets) and listed in the [official MCP Registry](https://registry.modelcontextprotocol.io) via `server.json`.

Claude Code / Cursor plugin marketplace:

```
/plugin marketplace add neonxp/ocwidgets
/plugin install ocwidgets@neonxp-mcp
```

### Shared host (SaaS)

```sh
ocwidgets --saas
```

Forbids reading local files and requesting private networks from server tools. By default (locally) local files are allowed — this is how `fetch_json` with paths and inlined images work.

### Flags

| Flag | Description |
|------|-------------|
| `--saas` | shared-host mode (no local files, no private networks) |
| `--version` | print version |

### Development

```sh
go run github.com/a-h/templ/cmd/templ@latest generate
go build ./... && go test ./...
```

Releases are cut with [goreleaser](https://goreleaser.com) from a tag:

```sh
GITEA_URL=https://gitrepo.ru GITEA_TOKEN=<token> goreleaser release --clean
```

## Русский

MCP-сервер, который рисует интерактивные виджеты прямо в диалоге (MCP Apps): графики, живые дашборды, карты, JSON-полотна и другое внутри OpenCode. Все ассеты вшиты в один бинарь — внешних зависимостей нет.

### Установка

Через npm (любая ОС/архитектура, нужен Node.js 16+; postinstall скачает бинарь под платформу и проверит sha256):

```sh
npm install -g ocwidgets
```

Или без установки:

```sh
npx -y ocwidgets
```

Отдельный скрипт (без Node.js) — скачает бинарь под твою ОС/архитектуру, проверит sha256 и положит его в `~/.local/bin`:

```sh
curl -fsSL https://gitrepo.ru/api/v1/repos/neonxp/ocwidgets/raw/HEAD/install.sh | sh
```

Через Go (нужен Go 1.26+):

```sh
go install gitrepo.ru/neonxp/ocwidgets/cmd/ocwidgets@latest
```

### Подключение в OpenCode

`opencode.json` (проект или `~/.config/opencode/`):

```json
{
  "mcp": {
    "widgets": {
      "type": "local",
      "command": ["npx", "-y", "ocwidgets"],
      "enabled": true
    }
  }
}
```

Если ставил бинарь (скрипт или `go install`) — укажи `"command": ["ocwidgets"]`.

После перезапуска сессии появятся инструменты: `widget_chart`, `widget_dashboard`, `widget_status`, `widget_bars`, `widget_timeline`, `widget_map`, `widget_heatmap`, `widget_gauge`, `widget_funnel`, `widget_stepper`, `widget_canvas`, `show_widget`, `fetch_json`, `list_templates`, `render_template`.

Тексты интерфейса виджетов следуют локали хоста/системы (русский или английский).

### Запуск на общей машине (SaaS)

```sh
ocwidgets --saas
```

Запрещает чтение локальных файлов и запросы в приватные сети из инструментов сервера. По умолчанию (локально) локальные файлы доступны — так работают `fetch_json` с путями и встроенные картинки.

### Флаги

| Флаг | Действие |
|------|----------|
| `--saas` | режим общего сервера (без локальных файлов и приватных сетей) |
| `--version` | версия |

### Разработка

```sh
go run github.com/a-h/templ/cmd/templ@latest generate
go build ./... && go test ./...
```

Релизы — [goreleaser](https://goreleaser.com) по тегу:

```sh
GITEA_URL=https://gitrepo.ru GITEA_TOKEN=<токен> goreleaser release --clean
```

## License

GPL-3.0-only
