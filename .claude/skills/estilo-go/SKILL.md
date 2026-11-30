---
name: estilo-go
description: Forma de programar en Go de este proyecto (módulos hexagonales, capas por prefijo de archivo, errores tipados, suites de testify con gomock). Usar siempre antes de escribir, modificar, refactorizar, testear o revisar código Go (code review), incluido un módulo, endpoint, entidad, repositorio o ejecutable nuevo.
---

# Estilo Go

Sirve para desarrollar y para revisar código (ver "Revisión de código").

El código nuevo tiene que parecer escrito por la misma persona que el existente. `internal/tvchannels` es la implementación de referencia: ante una duda que no esté acá, abrí el archivo equivalente y copiá su forma.

## Principios

- Simple y explícito antes que abstracto.
- Nunca helpers genéricos (ni paquetes o archivos `utils`, `helpers`, `common`). Para quitar repetición se crea un struct, type, módulo o función que pertenezca al contexto en el que se está trabajando; por ejemplo, un método `send` en la respuesta que se envía.
- Librería estándar primero: `net/http` (con rutas `"GET /ruta/{id}"` y `r.PathValue`), `log/slog`, `encoding/json`, `slices`, `uuid`. Sin frameworks web, ORM, librerías de validación ni contenedores de DI. No agregues dependencias sin preguntar.
- SOLID, arquitectura limpia y puertos/adaptadores.
- Identificadores, errores, logs y comentarios en inglés. La documentación de producto (`docs/`) va en español.

## Estructura

```
cmd/<ejecutable>/          inicialización y cableado
build/<ejecutable>/        Dockerfile
internal/<módulo>/         un módulo por concepto del dominio, un solo paquete
scripts/db/                migrations/, queries/, sqlc.yaml
web/                       static/ (archivos estáticos y SPA) y template/ (plantillas del servidor)
```

La estructura sigue [golang-standards/project-layout](https://github.com/golang-standards/project-layout). Los archivos web (HTML, CSS, JavaScript, plantillas) van en `web/`, nunca bajo `internal/`. Como `go:embed` no lee carpetas superiores, `web/files.go` los incrusta y `cmd/<ejecutable>` se los pasa al handler como `fs.FS`.

Dentro de un módulo no hay subpaquetes: la capa es el prefijo del archivo.

| Archivo | Contenido |
|---|---|
| `domain.<entidad>.go` | entidad, tipos propios, constantes, `Empty()`, `Validate()` |
| `domain.errors.go` | tipos de error y todas las constantes |
| `domain.gateways.go` | puerto de salida (store) |
| `domain.service.go` | casos de uso |
| `api.contracts.go` | request/response, builders de respuesta y envío |
| `api.errors.go` | `ApiError` y `FromError` |
| `api.gateways.go` | puerto que consume el handler |
| `api.handler.go` | handlers HTTP |
| `infrastructure.record.go` | `type Record sqlc.X` y su `To<Entidad>()` |
| `infrastructure.repository.go` | repositorio sobre sqlc |

La interfaz la declara quien la consume. El dominio no importa nada de API ni de infraestructura (ni `net/http`, ni `pgx`, ni `sqlc`).

## Forma del código

Constructores: reciben dependencias, devuelven el struct **por valor**; los métodos usan receiver puntero. Los campos de dependencias son privados.

```go
type Service struct {
	store TvChannelStoreGateway
}

func NewService(store TvChannelStoreGateway) Service {
	return Service{
		store: store,
	}
}
```

Nombres:

- Interfaces: `<Cosa>Gateway`. Implementaciones: `Service`, `Handler`, `<Cosas>StoreRepository`.
- Receivers cortos y descriptivos: `srv`, `h`, `repo`, `req`, `c`, `sig`, `set`.
- Variables que dicen qué son en el caso de uso: `candidate` (lo que se quiere guardar), `existing`, `created`/`createdChannel`, `list`.
- Enums: `type TVChannelStatus string`, constantes `TVChannelStatusActive = "ACTIVE"` y un slice con los valores válidos.

Control de flujo: guard clauses y retorno temprano; `if err := ...; err != nil` cuando solo importa el error; una línea en blanco entre bloques lógicos. Ante un error se devuelve el valor cero (`TvChannel{}`, o `nil` en slices). `context.Context` es siempre el primer parámetro en servicio y repositorio.

## Comentarios

Todo método y función lleva un comentario que dice qué hace, qué parámetros recibe y qué retorna. Va en inglés, en formato Go doc (empieza con el nombre). Si no recibe parámetros o no retorna nada, esa línea se omite. No aplica a código generado ni a las funciones de test.

```go
// GetChannel looks up a registered channel.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the channel, or ErrInvalidID if it does not exist and ErrInternal
// if the store fails.
func (srv *Service) GetChannel(ctx context.Context, id string) (TvChannel, error) {
```

Dentro del cuerpo, pocos comentarios: solo para explicar un porqué que el código no muestra.

## Dominio

- La entidad no tiene tags `json` ni conoce la base de datos.
- `Validate()` vive en la entidad, devuelve el primer error y usa las constantes de `domain.errors.go`.
- `Empty()` representa "no existe / sin usar"; no se usan punteros nil para eso.
- Los límites fijos se modelan con arrays (`type TvSignalSet [5]TvSignal`).

## Errores

Cada categoría es un `string` con método `Error()`: `ValidationError` (400), `MissingResourceError` (404), `InfrastructureError` (500). Los errores son constantes tipadas, nunca `errors.New` ni `fmt.Errorf` en el código de producción:

```go
ErrInvalidName ValidationError = "invalid name"
```

El tipo decide el status HTTP en `FromError`. Una categoría nueva requiere agregar su rama ahí.

## Servicio

Orden de un caso de uso: comprobar existencia (reutilizando el `Get` del servicio) → completar los campos que decide el servidor (ID, estado inicial, timestamps) → `Validate()` → llamar al store.

Los errores de validación se devuelven tal cual. Los del store se loguean y se ocultan:

```go
if err := srv.store.Create(ctx, &candidate); err != nil {
	slog.Error("error occurred trying to create channel", "error", err)
	return TvChannel{}, ErrInternal
}
```

El store recibe `*Entidad` al escribir; el servicio recibe y devuelve valores.

## API

Handler: decodificar → tomar IDs del path (pisan los del body) → llamar al servicio → responder. Sin lógica de negocio.

```go
createdChannel, err := h.service.AddChannel(r.Context(), req.ToChannel())
if err != nil {
	apiErr := FromError(err)
	apiErr.write(w)
	return
}

TvChannelResponseBuilder(createdChannel).build().send(w, http.StatusCreated)
```

Cada tipo de salida sabe escribirse: `ApiError.write(w)` para errores y `send(w, status)` en la respuesta. El handler no repite headers, status ni encoding.

La entidad se convierte en respuesta con un builder, un type definido sobre lo que se convierte y con método `build()`:

```go
type TvChannelResponseBuilder TvChannel          // build() TvChannelResponse
type TvChannelListResponseBuilder []TvChannel    // build() TvChannelResponseList
```

El receiver del builder se llama `builder`. Las listas también tienen su type de respuesta (`type TvChannelResponseList []TvChannelResponse`) con su propio `send`.

- Dentro de `write` y `send`, los headers se escriben antes de `WriteHeader`.
- JSON inválido: `ApiErrBadRequest("invalid or malformed json", err.Error())`.
- Contratos separados de la entidad, tags en camelCase. Entrada con `req.To<Entidad>()`; salida con `<Entidad>ResponseBuilder` y `<Entidad>ListResponseBuilder`.
- Las listas anidadas van como struct anónimo repetido en los contratos (así está hecho; no lo extraigas a un tipo sin que te lo pidan, los tests dependen de esa forma).
- Rutas: `/api/v1/<recurso en plural>`, registradas en `cmd/<ejecutable>/routes.go`.

## Persistencia

- SQL a mano en `scripts/db/queries/`, esquema en `scripts/db/migrations/NNNN_<nombre>.sql`; después `make sql`. No se edita `internal/sqlc`.
- El repositorio arma los `...Params`, loguea con `slog.Error` y contexto clave-valor, y devuelve un `InfrastructureError`.
- "No encontrado" no es error del repositorio: `errors.Is(err, pgx.ErrNoRows)` devuelve la entidad vacía y el servicio la convierte en `ErrInvalidID`.
- En un listado, una fila corrupta se loguea con `slog.Warn` y se omite.

## Cableado en `cmd/`

Dependencias como variables de paquete en `main.go`; una función `init<Cosa>()` por pieza, cada una en su archivo (`config.go`, `db.go`, `<módulo>.go`, `routes.go`). `log.Fatalf` solo acá. La configuración sale de variables de entorno.

## Tests

- Paquete externo (`<módulo>_test`): se prueba solo la API pública.
- Una suite de testify por unidad (`ServiceTestSuite`) con su `func TestService(t *testing.T)`.
- Mocks con gomock, generados por `//go:generate mockgen -source=<x>.gateways.go -destination=<x>.gateways_test.go -package=<módulo>_test`. Después de cambiar una interfaz: `make mocks`.
- Fixtures como métodos de la suite (`validAddChannelRequest()`, `existingTvChannel()`) con datos realistas; cada test modifica solo lo que prueba.
- Nombres: `Test<Operación>With<Condición>` y `Test<Operación>Successfully`. En tests de entidad: `TestInvalid<Campo>`.
- Un test por rama, sin table-driven tests.
- Estructura preparar / ejecutar / verificar, separadas por líneas en blanco.
- Handler: `httptest.NewRequest`, `req.SetPathValue`, `httptest.NewRecorder`, llamando al método directamente.
- Repositorio: PostgreSQL en memoria con `pgmem`, aplicando la migración real y haciendo `TRUNCATE` en `SetupTest`. Verificar el estado guardado, también cuando la operación falla.
- Usar `s.Require()` cuando no tiene sentido seguir, `s.NoError` / `s.ErrorIs` para errores, y comparar siempre lo obtenido contra lo esperado (no contra sí mismo).

## Orden para una funcionalidad nueva

1. Dominio: entidad, validaciones, errores, puerto, servicio.
2. Persistencia: migración, queries, `make sql`, record, repositorio.
3. API: contratos, puerto, handler.
4. Cableado y rutas en `cmd/`.
5. `make mocks`, tests de cada capa.
6. `gofmt -l .`, `go vet ./...`, `go test ./...`.

## Revisión de código

Al revisar, este documento es el criterio. No modifiques código salvo que te lo pidan.

1. Revisá lo que indique el usuario; si no indica nada, los cambios sin commitear.
2. Corré `gofmt -l .`, `go vet ./...` y `go test ./...`.
3. Buscá primero bugs y tests que no pueden fallar; después, desvíos de este estilo.
4. Informá cada hallazgo con archivo y línea, qué pasa y cómo corregirlo, ordenados por gravedad. Separá los que ya existían de los que introduce el cambio.

## Alcance

Hacé lo pedido y respetá las decisiones documentadas en `CLAUDE.md`. Si ves un bug o una inconsistencia en código existente, avisá en vez de corregirlo de paso, y no la repliques en código nuevo.
