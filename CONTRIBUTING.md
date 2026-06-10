# Contributing

## Development

- Keep changes focused and minimal.
- Do not commit generated files such as `dist/`, `bin/`, `node_modules/` or local runtime data.
- Keep secrets in local config files or environment variables only.
- Run relevant builds before opening a pull request.

## Build Checks

```bash
cd cloud-platform/backend && go build ./...
cd cloud-platform/frontend && npm install && npm run build
cd site-client/frontend && npm install && npm run build
cd site-client && go build ./...
```
