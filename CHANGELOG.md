# Changelog

## v0.5.2 — 2026-12-18

### Cambiado

- Integración de los PRs de dependencias: `charm.land/bubbletea/v2` 2.2.0 → 2.3.0, `github.com/coder/websocket` 1.8.15 → 1.8.16, `golang.org/x/sys` 0.50.0 → 0.51.0 y `golang.org/x/term` 0.48.0 → 0.49.0.
- `golang.org/x/net` 0.62.0 → 0.64.0 y `golang.org/x/crypto` 0.59.0 → 0.60.0.

### Corregido

- Vulnerabilidades detectadas por `govulncheck -mode binary` en `v0.5.1`: `GO-2026-7051`, `GO-2026-7052` y las del estándar de Go 1.27.4 (`GO-2026-7037`, `GO-2026-7038`, `GO-2026-7039`, `GO-2026-7049`), corregidas con `x/net v0.64.0` y Go 1.27.5.

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e`, `make vuln` (source y binary con Go 1.27.5), `make tui-smoke`, `make web-smoke` y `make build-all` verdes.

## v0.5.1 — 2026-12-10

### Cambiado

- Eliminados `baseOK`, `flusher.full`, `pageStyle` y los envoltorios `max`/`maxInt`; formateadores compartidos en `internal/humanfmt` (Fase 4).
- Los avisos de `store.Warn` se muestran en el marco de la TUI en lugar de escribir a `stderr` durante AltScreen.
- CI con `golangci-lint` v2.13 (`govet`, `ineffassign`) y `make web-smoke` en Ubuntu.
- Cobertura de `orchestrator` al 83.4% y benchmarks de `Client.Do` y del rate schedule open-loop.
- Web UI accesible (`aria-label`, `aria-live`, foco visible, `button.raw`) y búsqueda binaria en los tooltips de las gráficas.

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e`, `make vuln`, `tui-smoke` y `web-smoke` verdes.

## v0.5.0 — 2026-12-10

### Cambiado

- `PreparedStep` ejecuta mediante un `Driver` de protocolo y una `Session` por VU; `Plan.EnvRefs` deriva los secretos de los pasos compilados (ARQ-01).
- El menú interactivo se movió de `internal/cli` a `internal/menu`; `results.Filter` y `results.Compare` son compartidos por CLI, menú y web (ARQ-02).
- `orchestrator` unifica Plain/TUI detrás de `Presenter` y un solo bucle de coordinación (ARQ-03).
- Umbrales con `ThresholdID` estable y respaldo por nombre en la Web UI (ARQ-04).
- Constantes de límites compartidas, `migrateRecord` para `RunRecord` y `flock` portable con build tags (ARQ-05).

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e`, `make vuln`, `tui-smoke` y `web-smoke` verdes.

## v0.4.5 — 2026-12-10

### Corregido

- Redirecciones cross-origin y URLs absolutas dejan de reenviar cabeceras sensibles; se bloquea el downgrade HTTPS → HTTP (SEC-02).
- `siafu serve` añade CSP, `X-Frame-Options`, `Referrer-Policy`, validación de `Host` loopback y timeouts completos (SEC-03).
- Límites de lectura para configuración y CA; el store usa `os.OpenRoot`, tamaños máximos y no sigue symlinks (SEC-04).
- `Engine` sin ticker por VU, ramp-down O(1) y pool open-loop persistente con drops agrupados (PERF-01).
- Hot-path de `httpx`/`vars`: pool de chunks, decodificación JSON única, plantillas estáticas, `lazyJar` atómico y cuerpos vacíos sin allocación (PERF-02).
- `logbuf`: rate-limit también para WARN y `Tail(n)` para la TUI (PERF-03).
- Ventana de métricas fija de 5 s y corrección de `RPSRecent`/`RPSPeak` en los primeros segundos (PERF-04).
- `Store.List` con lock compartido, directorios temporales únicos y `admission` reservando `analysis_budget_mb` (PERF-05).

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e`, `make vuln`, `tui-smoke` y `web-smoke` verdes.

## v0.4.4 — 2026-12-10

### Corregido

- Cierre del transporte HTTP/3 y de conexiones idle en modo open-loop y en fallos de inicialización (BUG-01).
- Conteo real de bytes leídos y detección de `body_too_large` al drenar por presupuesto de análisis (BUG-02).
- Secretos de WebSocket incluidos en `EnvRefs`, redacción de URLs `ws/wss` y `Scrub` en logs (SEC-01).
- Ciclo de vida WebSocket: conexión duplicada sin dial, clasificación de cancelación/timeout, cierre acotado y validaciones RFC 6455 (BUG-04).
- Canales cerrados sin spin, reporte abortado conservado en la TUI y `Engine.Start` single-flight (BUG-03).
- RPS de corridas abortadas, diagnóstico HTTP/2-3 y WebSocket, truncado ANSI, deltas negativos, `X` mayúscula y correcciones de la Web UI (BUG-05).
- Saneado completo de secuencias ANSI y sin escrituras directas a `stderr` durante AltScreen (SEC-05).

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e` y `make vuln` verdes.

## v0.4.3 — 2026-12-06

### Cambiado

- `charm.land/bubbletea/v2` 2.1.1 → 2.2.0.
- `charm.land/bubbles/v2` 2.2.1 → 2.2.2.
- `charm.land/lipgloss/v2` 2.1.0 → 2.1.1.
- `github.com/charmbracelet/x/ansi` 0.11.9 → 0.12.0.
- `github.com/quic-go/quic-go` 0.65.0 → 0.66.0.
- `github.com/shirou/gopsutil/v4` 4.26.10 → 4.26.11.
- Transitivas: `purego 0.11.3`, `go-runewidth 0.0.31`, `uniseg` y `perfstat` actualizadas.

### Verificación

- `go test ./...`, `make check` (con `-race`), `make e2e` y `make vuln` verdes.

## v0.4.2 — 2026-11-12

### Corregido

- El motor retira solo los VUs sobrantes durante la rampa de bajada, sin reponer VUs por error ni inflar `SpawnedVUs`.
- El test de configuración inválida de la TUI usa una ruta temporal corta, compatible con macOS.

### Cambiado

- GitHub Actions: `actions/checkout@v7` y `actions/setup-go@v7`.
- `charm.land/lipgloss/v2` 2.0.6 → 2.1.0.

### Añadido

- `scripts/check-parity.sh` para verificar la paridad de contenido entre el repo público y el mirror privado.

### Verificación

- `go test ./...`, `make check`, `make e2e` y `make vuln` verdes.

## v0.4.1 — 2026-11-12

### Corregido

- `httpx.Transport.Close()` libera el socket UDP y el goroutine de `http3.Transport` al terminar cada corrida; antes `CloseIdleConnections` dejaba esos recursos vivos en procesos de larga duración como la TUI.
- El motor usa `Close()` al finalizar la corrida en lugar de solo cerrar conexiones idle.

### Verificación

- `go test ./...`, `-race`, `make check` y `make vuln` verdes.

## v0.4.0 — 2026-11-12

### Añadido

- Soporte de HTTP/3 sobre QUIC con `target.http_version: 3` explícito.
- Transporte `http3.Transport` con TLS 1.3, `ca_file`, `insecure_skip_verify` y métricas `Protocol: "HTTP/3.0"`.
- Modo estricto: `3` falla si el servidor no negocia HTTP/3.
- Tests locales con `http3.Server` en loopback, concurrencia y `-race`.
- Dependencia directa `github.com/quic-go/quic-go v0.65.0`.
- Actualización de dependencias transitivas para `govulncheck`: `golang.org/x/net v0.62.0`, `golang.org/x/text v0.44.0`, `golang.org/x/crypto v0.59.0`.

### Cambiado

- `httpx.Transport` separa el transporte de peticiones (`HTTP`) del transporte HTTP/1.1 para WebSocket (`WS`).
- El handshake WebSocket usa un transporte compartido en lugar de clonar uno por VU.
- El motor cierra las conexiones idle del transporte al terminar la corrida.

### Limitaciones

- `3` no está disponible sobre `http://` (h3c no soportado).
- `auto` no descubre HTTP/3 por Alt-Svc.
- HTTP/3 no pasa por `HTTP_PROXY`/`HTTPS_PROXY`.
- WebSocket sigue usando HTTP/1.1, también con `http_version: 3`.

### Verificación

- `go test ./...`, `-race` en paquetes críticos, `make check`, `make e2e` y `make vuln` verdes.

## v0.3.0 — 2026-11-11

### Añadido

- Soporte de WebSocket cliente con pasos `connect`, `send`, `receive` y `close`.
- Conexiones persistentes por VU, con nombre (`connection`), headers, subprotocolos, timeout, mensajes de texto y binarios.
- Checks de handshake, `message_contains` en texto y `max_duration`; cierre automático al terminar cada iteración.
- Métricas de WebSocket (`Protocol: "WebSocket"`, bytes, duración, errores `ws_*`) en reporte, `run.json` y web.
- Endpoint `/ws` de echo en el demo y `examples/websocket.yaml`.
- Caso WebSocket en `make e2e`.
- Dependencia directa `github.com/coder/websocket v1.8.15`.

### Limitaciones

- El handshake WebSocket usa HTTP/1.1; WebSocket sobre HTTP/2 extendido no está soportado.
- Sin reconexión automática, ping explícito, compresión ni checks de mensajes binarios.
- `extract` no está soportado en pasos WebSocket v1.

### Verificación

- `go test ./...`, `-race` en paquetes críticos, `make check`, `make e2e` y `make vuln` verdes.

## v0.2.0 — 2026-11-11

### Añadido

- Menú interactivo de pantalla completa en la terminal, con navegación por flechas, historial, ejecución, validación, web, mantenimiento y ajustes.
- HTTP/2 sobre HTTPS con `target.http_version: auto | 1.1 | 2`.
  - `auto`: HTTP/2 si el servidor lo ofrece; fallback a HTTP/1.1.
  - `1.1`: fuerza HTTP/1.1.
  - `2`: exige HTTP/2 y falla si el servidor negocia HTTP/1.1.
- Contadores de protocolo en métricas, reporte de texto, `run.json` y UI web.
- `make vuln` y workflow de seguridad con `govulncheck` en CI y ejecución diaria.

### Seguridad

- Saneado de secuencias de terminal en menú, CLI, reporte, TUI y logs.
- Límites de longitud en campos de la TUI (256/4096).
- `prune` borra exactamente las corridas previsualizadas (`PruneIDs`).
- Rutas YAML que empiezan por `-` se normalizan.
- Redacción de credenciales del target en la TUI.
- Redacción de secretos explícitos cortos (`NewExplicit`).

### Cambios de comportamiento

- `target.http_version` usa `auto` por defecto. En objetivos HTTPS puede negociar HTTP/2; usa `http_version: 1.1` para conservar el comportamiento anterior.
- h2c, HTTP/3, gRPC y WebSockets siguen fuera de alcance.

### Documentación

- README ES/EN actualizados con menú, HTTP/2, límites y `make vuln`.
- Referencias al directorio privado `doc/` eliminadas de los README.

### Verificación

- `go test ./...`, `go test -race` en paquetes críticos, `make check`, `make e2e` y `make vuln` verdes.
- `govulncheck`: sin vulnerabilidades conocidas en fuente y binario.

## v0.1.0

- Versión inicial del proyecto.
