# DevBox Desktop

A Wails v2 desktop sync client for DevBox.

## Requirements

- Go 1.23+
- Node.js
- webkit2gtk-4.0 (Linux) / WebKit (macOS) / WebView2 (Windows)

## Live Development

```bash
wails dev
```

## Building

```bash
wails build
```

## Headless Sync CLI

```bash
go run ./cmd/sync -email=user@example.com -password=secret -workspace=uuid -folder=/path/to/sync
```
