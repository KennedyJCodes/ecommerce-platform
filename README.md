# Ecommerce Platform

**Proyecto personal** en evolución: una **plataforma de comercio electrónico** con API en Go, frontend estático (HTML/CSS), usuarios (con verificación por email), productos y comentarios.

El proyecto está orientado a un ecommerce general; algunos datos de ejemplo y textos heredados todavía pueden mencionar relojes.

## Contenido

- [Qué es este proyecto](#qué-es-este-proyecto)
- [Stack y herramientas](#stack-y-herramientas)
- [Arquitectura del código](#arquitectura-del-código)
- [Clonar el proyecto](#clonar-el-proyecto)
- [Requisitos previos](#requisitos-previos)
- [Puesta en marcha con Docker](#puesta-en-marcha-con-docker)
- [Ficheros de Docker Compose](#ficheros-de-docker-compose)
- [Versión y commit en los logs](#versión-y-commit-en-los-logs)
- [Variables de entorno](#variables-de-entorno)
- [Puertos y servicios](#puertos-y-servicios)
- [Base de datos](#base-de-datos)
- [API HTTP](#api-http)
- [Desarrollo local sin Docker](#desarrollo-local-sin-docker)
- [Tests](#tests)
- [CI en GitHub Actions](#ci-en-github-actions)
- [Seguridad y secretos](#seguridad-y-secretos)
- [Solución de problemas](#solución-de-problemas)

## Qué es este proyecto

Es una aplicación web monolito **API + estáticos**: el backend en **Go** expone rutas REST y entrega los archivos del directorio `frontend` (HTML y CSS). Los datos persistentes viven en **MySQL**; **Redis** se usa para soporte de la aplicación (por ejemplo tokens CSRF y los registros pendientes de verificación, que caducan a los 10 minutos). El esquema y los datos de ejemplo se crean con migraciones versionadas (golang-migrate) que ejecuta el servicio `migrate` de Docker Compose antes de arrancar el backend.

No es un producto comercial cerrado: es una base en evolución para construir una plataforma de ecommerce.

Funcionalidades principales hoy:

- Página principal y archivos estáticos.
- Registro con verificación por email (código de 6 dígitos enviado con Resend, válido 10 minutos), login y logout (JWT en cookies HTTP-only; rutas sensibles protegidas).
- Listado de productos, filtro por marca y detalle por ID.
- Listado de comentarios y alta de comentarios (ruta protegida con autenticación y CSRF).
- Rate limiting por IP, CORS diferenciado para rutas públicas y privadas, cabeceras de seguridad HTTP.


## Stack y herramientas

| Área | Tecnología |
|------|------------|
| Lenguaje runtime | Go 1.23 |
| HTTP | `net/http`, enrutador [gorilla/mux](https://github.com/gorilla/mux) |
| Configuración | [Viper](https://github.com/spf13/viper) y **variables de entorno** (fichero `.env`) |
| MySQL | Driver [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql), acceso con [sqlx](https://github.com/jmoiron/sqlx) |
| Redis | [go-redis v9](https://github.com/redis/go-redis) |
| Autenticación | JWT ([golang-jwt/jwt](https://github.com/golang-jwt/jwt)), hashing con [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto) |
| Email | API HTTP de [Resend](https://resend.com) (códigos de verificación) |
| Contenedores | Docker, Docker Compose |
| Base de datos (contenedor) | MySQL 8.0 |
| Migraciones | [golang-migrate](https://github.com/golang-migrate/migrate) (imagen `migrate/migrate`, servicio `migrate` de Compose) |
| Caché / sesión (contenedor) | Redis 7 (Alpine) |
| Frontend | HTML y CSS estático (sin bundler en el repositorio) |

## Arquitectura del código

El backend sigue una organización por capas inspirada en **hexagonal / puertos y adaptadores**:

- `cmd/api`: punto de entrada del binario.
- `internal/core`: dominio, servicios y puertos (interfaces).
- `internal/adapters/primary/http`: handlers HTTP y middleware.
- `internal/adapters/secondary`: repositorios MySQL, Redis, archivos estáticos.
- `internal/bootstrap`: cableado de infraestructura y middlewares.
- `internal/config`: carga y validación de configuración.
- `pkg`: utilidades compartidas (cookies, rate limiter, errores, etc.).

## Clonar el proyecto

```bash
git clone https://github.com/KennedyJCodes/ecommerce-platform.git
cd ecommerce-platform
```

## Requisitos previos

- [Docker](https://docs.docker.com/get-docker/) y [Docker Compose](https://docs.docker.com/compose/) (plugin V2).
- Una cuenta de [Resend](https://resend.com) con una API key y un remitente permitido (para enviar los códigos de verificación).
- Para desarrollo fuera de contenedor: Go 1.23+, MySQL 8 y Redis 7 accesibles según tu configuración.

## Puesta en marcha con Docker

1. Si aún no has clonado el repositorio, sigue las instrucciones de [Clonar el proyecto](#clonar-el-proyecto).

2. **Crear el fichero de entorno** en la raíz del proyecto a partir del ejemplo:

   ```bash
   cp .env.example .env
   ```

   Edita `.env` y define al menos:

   - `MYSQL_ROOT_PASSWORD`: contraseña del usuario `root` de MySQL.
   - `MYSQL_DATABASE`: nombre de la base de datos.
   - `REDIS_PASSWORD`: contraseña que usará Redis con `requirepass`.
   - `SECURITY_JWT_JWT_SECRET`: cadena larga y aleatoria para firmar JWT.
   - `RESEND_EMAIL_API_KEY` y `RESEND_EMAIL_FROM`: API key y remitente de tu cuenta de [Resend](https://resend.com). Sin ellas el backend no arranca, y sin una key válida no se envían los códigos, así que no podrás completar un registro.

3. **Levantar los servicios** desde la raíz del repositorio:

   ```bash
   docker compose up --build
   ```

   La primera vez, el servicio `migrate` aplicará las migraciones de `backend/migrations` (tablas y datos de ejemplo) antes de que arranque el backend.

4. **Abrir la aplicación** en el navegador:

   - Aplicación: [http://localhost:8080](http://localhost:8080)

Para parar los contenedores: `Ctrl+C` o `docker compose down`. Los datos de MySQL persisten en el volumen Docker `mysql_data`. Si necesitas **reinicializar la base desde cero**, elimina el volumen: `docker compose down -v` (esto borra los datos de MySQL).

Puedes iniciar el stack con un script que obtiene la versión (último tag disponible, o el hash si no hay tags) y el commit actual desde Git, los pasa como argumentos de build y luego ejecuta `docker compose up --build`.

En WSL o Linux:

```bash
bash scripts/docker-up.sh
```

Para usar los ajustes de producción, agrega `--production` en WSL/Linux:

```bash
bash scripts/docker-up.sh --production
```

### Ficheros de Docker Compose

Además de `docker-compose.yml` en la raíz del repositorio hay dos ficheros opcionales que conviene conocer:

| Fichero | Rol |
|---------|-----|
| `docker-compose.yml` | Definición principal: MySQL, el servicio `migrate` (migraciones), Redis, backend, red `app-network`, volúmenes, límites opcionales de CPU/memoria y **healthcheck del backend** (HTTP vía `wget`). |
| `docker-compose.override.yml` | Si existe en la raíz, **Docker Compose lo fusiona automáticamente** con el fichero principal (no hace falta pasar `-f`). En este proyecto monta `./frontend` en el contenedor del backend para **editar estáticos sin reconstruir la imagen**. Si prefieres servir solo lo copiado en la imagen, renombra o elimina este fichero antes de levantar el stack. |
| `docker-compose.prod.yml` | Fragmento con ajustes orientados a un despliegue más parecido a producción (reinicio, recursos, `ENV=production`, healthcheck del backend). **No** se aplica solo: indica ambos ficheros al ejecutar Compose, por ejemplo: |

```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml up --build -d
```

Con `docker-compose.prod.yml`, MySQL y Redis suelen publicarse en el host en los puertos **3306** y **6379** (no en 3307/6380). Comprueba que no choquen con instancias locales.

En el **compose base** y en **`docker-compose.prod.yml`**, el healthcheck del backend usa `wget`. La imagen final (`backend/Dockerfile`, etapa Alpine) **no** instala `wget` por defecto: el contenedor puede quedar *unhealthy* hasta que añadas la herramienta al `Dockerfile` o cambies el `test` del healthcheck (por ejemplo con un binario ya presente en la imagen).

### Versión y commit en los logs

Al arrancar, el backend registra `version`, `commit`, `env`, `mode` y `port`. El log de conexión a MySQL incluye host, puerto y nombre de la base; nunca registra la contraseña.

El script `scripts/docker-up.sh` lee estos valores desde Git en la máquina que construye la imagen. Si usas `docker compose up --build` directamente, Compose usa los valores por defecto `APP_VERSION=dev` y `GIT_COMMIT=unknown`.

En un despliegue automatizado, el pipeline de CI/CD debe pasar `APP_VERSION` y `GIT_COMMIT` como argumentos al construir la imagen. Por ejemplo, puede usar el tag de la release como `APP_VERSION` y el hash del checkout como `GIT_COMMIT`. El servidor de producción solo necesita ejecutar la imagen resultante; no necesita acceso al repositorio Git.

## Variables de entorno

La configuración se basa en **variables de entorno**, documentadas en [`.env.example`](.env.example). Docker Compose inyecta en el servicio `backend` las credenciales de MySQL y Redis, el secreto JWT y la configuración de Resend; el resto (rate limiting, etc.) puedes definirlo en tu `.env` siguiendo ese mismo ejemplo.

En código, las claves que lee Viper coinciden con el nombre de las variables de entorno en mayúsculas (por ejemplo `DATABASE_HOST`, `REDIS_PORT`). `AutomaticEnv()` permite sobrescribir los valores definidos por defecto con variables del sistema operativo (incluidas las que inyecta Docker Compose en el contenedor).

`LOG_LEVEL` controla el nivel mínimo de los logs y admite `DEBUG`, `INFO`, `WARN` y `ERROR`. Si no se puede cargar la variable, la configuración usa `INFO` como valor por defecto. Para desarrollo local puedes usar `DEBUG`; en producción se recomienda `INFO` o un nivel superior. La configuración considera `LOG_LEVEL` una clave obligatoria, pero su valor por defecto permite que la aplicación continúe cuando no está definida explícitamente.

## Puertos y servicios

| Servicio | Puerto en tu máquina | Puerto dentro de la red Docker |
|----------|----------------------|--------------------------------|
| Backend HTTP | **8080** | 8080 |
| MySQL | **3307** | 3306 |
| Redis | **6380** | 6379 |

Los puertos **3307** y **6380** evitan choques con instalaciones locales de MySQL y Redis en los puertos por defecto.

Si levantas el stack con `docker-compose.prod.yml`, en el host pueden publicarse **3306** y **6379**; los detalles están en [Ficheros de Docker Compose](#ficheros-de-docker-compose).

## Base de datos

- **Motor**: MySQL 8.0, base definida por `MYSQL_DATABASE`, charset `utf8mb4`.
- **Inicialización**: migraciones versionadas en `backend/migrations` (archivos `.up.sql` / `.down.sql`), aplicadas por el servicio `migrate`. Incluyen datos semilla.

Tablas principales:

| Tabla | Descripción breve |
|-------|-------------------|
| `user_registration` | Usuarios verificados (usuario, email, contraseña hasheada, fecha de verificación). |
| `products` | Catálogo (nombre, descripción, precio, stock, marca, imagen, etc.). |
| `comments` | Comentarios y valoraciones ligados a usuarios. |

**Redis** almacena información efímera: tokens CSRF, tokens revocados y registros pendientes de verificación (con TTL). No sustituye a MySQL como fuente de verdad del negocio.

## API HTTP

Todas las rutas bajo el mismo origen que sirve el backend (por defecto `http://localhost:8080`). Resumen:

| Método | Ruta | Autenticación | Descripción |
|--------|------|---------------|-------------|
| GET | `/` | No | Página principal. |
| GET | `/comments` | No | Lista de comentarios. |
| GET | `/products` | No | Lista de productos. |
| GET | `/product-id/{id}` | No | Detalle de un producto. |
| GET | `/products-brand/{brand}` | No | Productos por marca. |
| POST | `/register` | No | Valida los datos, guarda el registro como pendiente y envía un código por email (emite la cookie `pending_user_id`). |
| POST | `/verify` | No (requiere la cookie `pending_user_id`) | Recibe `{"code": "123456"}`, crea el usuario y emite cookies de sesión y CSRF. |
| POST | `/login` | No | Inicio de sesión. |
| POST | `/refresh` | Cookie de refresh | Renueva los tokens de sesión. |
| POST | `/logout` | Sí (JWT) + CSRF | Cierra la sesión. |
| POST | `/comments/newComments` | Sí (JWT) + CSRF | Alta de comentario. |

Las rutas `POST` que reciben JSON validan `Content-Type: application/json`
(también con parámetros como `charset=utf-8`), rechazan campos desconocidos,
aceptan un solo valor JSON por request y limitan el tamaño del cuerpo para
evitar payloads excesivos: autenticación usa 8 KiB y comentarios usa 16 KiB.

Los ficheros estáticos (CSS, imágenes, etc.) se sirven bajo rutas registradas por `StaticFileHandler` (mismo servidor).

## Desarrollo local sin Docker

1. Instala y arranca **MySQL** y **Redis** localmente, o usa solo los servicios de datos en Docker (incluido `migrate`, que crea las tablas):

   ```bash
   docker compose up mysql redis migrate
   ```

2. Si el backend corre **en tu máquina** y las bases de datos en Docker, apunta el host a `127.0.0.1` y los puertos publicados (**3307** para MySQL, **6380** para Redis) mediante variables de entorno.

3. Desde el directorio `backend`:

   ```bash
   go run ./cmd/api
   ```

   Asegúrate de cumplir la validación de configuración (JWT, credenciales MySQL y Redis, timeouts de Redis, configuración de Resend, etc.); revisa `internal/config/config.go` y `.env.example`.

## Tests

Por ahora la cobertura de pruebas es **reducida**; la intención es **ir añadiendo tests a medida que avance el proyecto** (unitarios, de integración con la base de datos, etc.).

Cuando quieras ejecutar los que ya existan, desde `backend`:

```bash
go test ./...
```

### CI en GitHub Actions

En [`.github/workflows/ci.yml`](.github/workflows/ci.yml) hay un workflow **CI** que, en **push y pull request hacia la rama `master`**, ejecuta en paralelo:

- **Test**: `go vet ./...`, `go build ./cmd/api` y `go test -race -cover ./...` dentro de `backend/`.
- **Docker Build**: `docker build -f backend/Dockerfile` desde la raíz del repositorio (respeta [`.dockerignore`](.dockerignore) para el contexto de build).

Si trabajas sobre otras ramas, ese workflow **no** se dispara hasta que abras un PR contra `master` (o amplíes la lista `branches` en el YAML).

## Seguridad y secretos

- No subas **contraseñas, secretos JWT ni API keys de Resend** al repositorio. Los ficheros con secretos deben permanecer solo en tu máquina: revisa [`.gitignore`](.gitignore) (incluye `.env` y `backend/internal/config/.env`, entre otros).
- En producción usa secretos rotados, HTTPS y revisa CORS y rate limits según tu despliegue.

## Solución de problemas

- **El backend no arranca tras `docker compose up`**: espera a que los healthchecks de MySQL y Redis pasen a “healthy” y a que el servicio `migrate` termine; el servicio `backend` depende de ellos. Si el backend queda *unhealthy* pero responde en el navegador, revisa el healthcheck con `wget` (ver [Ficheros de Docker Compose](#ficheros-de-docker-compose)).
- **MySQL vacío o sin tablas**: revisa los logs del servicio `migrate` con `docker compose logs migrate`. Para reiniciar desde cero usa `docker compose down -v` (perderás datos).
- **Error de conexión desde el host a la base**: recuerda usar el puerto **3307** (no 3306) cuando te conectes desde fuera de Docker Compose.
