# Chirpy

API REST en Go para una red social de mensajes cortos ("chirps"), con PostgreSQL.

## Funcionalidades

- Registro, login y actualización de usuarios (contraseñas con argon2id)
- Autenticación con JWT (1 hora) y refresh tokens revocables (60 días)
- Crear, listar y borrar chirps (máximo 140 bytes, con filtro de palabras)
- Webhook para activar la suscripción Chirpy Red
- Métricas de visitas y reset para desarrollo

## Requisitos

- Go 1.27.4 o superior
- PostgreSQL
- goose v3 (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

Opcional, solo para desarrollo: sqlc (si modificás `sql/queries/`).

## Instalación

```bash
git clone https://github.com/Lyebon/chirpy.git
cd chirpy
psql -U postgres -h localhost -c "CREATE DATABASE chirpy;"
```

Creá un archivo `.env` en la raíz:

```bash
# Conexión a PostgreSQL (sslmode=disable para uso local)
DB_URL="postgres://usuario:password@localhost:5432/chirpy?sslmode=disable"
# "dev" habilita POST /admin/reset
PLATAFORM="dev"
# Clave para firmar los JWT: openssl rand -hex 64
SECRET=""
# API key que Polka envía al webhook
POLKAPI=""
```

Aplicá las migraciones y levantá el servidor:

```bash
goose -dir sql/schema postgres "postgres://usuario:password@localhost:5432/chirpy?sslmode=disable" up
go run .
```

El servidor queda en `http://localhost:8080`.

## Endpoints

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| GET | `/api/healthz` | - | Estado del servidor |
| POST | `/api/users` | - | Crear usuario |
| PUT | `/api/users` | Bearer (JWT) | Cambiar email y contraseña |
| POST | `/api/login` | - | Obtener JWT y refresh token |
| POST | `/api/refresh` | Bearer (refresh) | Nuevo JWT |
| POST | `/api/revoke` | Bearer (refresh) | Revocar refresh token |
| GET | `/api/chirps` | - | Listar chirps (`?author_id=<uuid>` opcional) |
| POST | `/api/chirps` | Bearer (JWT) | Crear chirp |
| DELETE | `/api/chirps/{chirpID}` | Bearer (JWT) | Borrar un chirp propio |
| POST | `/api/polka/webhooks` | ApiKey | Activar Chirpy Red |
| GET | `/admin/metrics` | - | Visitas a `/app/` |
| POST | `/admin/reset` | solo `dev` | **Borra todos los usuarios** |

## Ejemplo de uso

```bash
curl -X POST http://localhost:8080/api/users \
  -d '{"email":"ana@example.com","password":"123456"}'

curl -X POST http://localhost:8080/api/login \
  -d '{"email":"ana@example.com","password":"123456"}'

# usá el "token" que devolvió el login
curl -X POST http://localhost:8080/api/chirps \
  -H "Authorization: Bearer <token>" \
  -d '{"body":"Hola Chirpy"}'
```

## Tests

```bash
go test ./...
```