# Configuración de mate-sdlc

Sin secretos: nunca guardes aquí claves, tokens ni contraseñas.

## Seguimiento
- **Proveedor:** archivos

## Proyectos

| Proyecto | Carpetas | Verificar | Se despliega | Usado por |
|---|---|---|---|---|
| api | `cmd/api`, `build/api`, `api/`, `internal/tvchannels`, `internal/sqlc`, `scripts/db` | `go build ./cmd/api && go vet ./cmd/api ./internal/tvchannels ./internal/sqlc && go test ./cmd/api ./internal/tvchannels` | sí | — |
| core | `cmd/core`, `build/core`, `assets/video`, `scripts/video` y sus módulos en `internal/` | `go build`, `go vet` y `go test` sobre `cmd/core`, `assets` y sus módulos | sí | — |
| web | `cmd/web`, `build/web`, `web`, `internal/channeladmin` | `go build -o /dev/null ./cmd/web && go vet ./cmd/web ./web ./internal/channeladmin ./internal/health && go test ./cmd/web ./internal/channeladmin` | sí | — |
| compartido | `internal/health`, `go.mod`, `Makefile`, `docker-compose.yaml`, `scripts/*.sh` | lo de cada proyecto que lo usa | no | api, core, web |
