# Users API

API REST en Go para gestionar usuarios (crear, consultar, modificar y borrar). Se ha desarrollado como prueba técnica de backend.

## Finalidad

Ofrecer un servicio sencillo y bien estructurado que permita gestionar un modelo de datos `User` (nombre, apellido y email) guardado en una base de datos MySQL. El proyecto se centra en tres puntos: una arquitectura limpia (MVC), un despliegue reproducible con Docker y un análisis de seguridad de la API (ver [SECURITY.md](SECURITY.md)).

## Tecnologías

- **Go** con el framework **Gin** para la API REST.
- **GORM** como ORM, con el driver de **MySQL 8.4**.
- **Docker** y **Docker Compose** para levantar la API y la base de datos juntas.

## Arquitectura

Se sigue el patrón MVC adaptado a una API: la "vista" es la respuesta JSON.

```
users-api/
├── cmd/api/main.go          # Punto de entrada: conecta todas las capas
├── internal/
│   ├── config/              # Lectura de variables de entorno
│   ├── database/            # Conexión a MySQL y migración automática
│   ├── models/              # Modelo User y datos de entrada
│   ├── repositories/        # Acceso a la base de datos
│   ├── services/            # Lógica de negocio y validaciones
│   ├── controllers/         # Capa HTTP: peticiones y respuestas
│   ├── routes/              # Asocia cada URL con su controlador
│   └── middleware/          # Rate limit, límite de tamaño y cabeceras
├── Dockerfile
├── docker-compose.yml
├── .env.example
└── SECURITY.md
```

Flujo de una petición:

```
Petición → middleware → routes → controller → service → repository → MySQL
```

Cada capa solo conoce a la siguiente: el controlador no accede a la base de datos y el repositorio no sabe nada de HTTP.

## Puesta en marcha

Requisitos: **Docker** y **Docker Compose**.

1. Clonar el repositorio y entrar en la carpeta.
2. Crear el archivo de configuración a partir de la plantilla:

   ```bash
   cp .env.example .env
   ```

   En PowerShell: `Copy-Item .env.example .env`.

3. Editar `.env` y rellenar `DB_PASSWORD` y `DB_ROOT_PASSWORD` con contraseñas propias. Son obligatorias: sin ellas MySQL no arranca.
4. Levantar API y base de datos:

   ```bash
   docker compose up -d --build
   ```

5. Comprobar que funciona:

   ```bash
   curl http://localhost:8080/health
   ```

   Respuesta esperada: `{"status":"ok"}`.

La API espera a que MySQL esté listo antes de arrancar y crea la tabla `users` automáticamente.

Para parar los servicios: `docker compose down` (añadir `-v` borra también los datos).

### Ejecución local (opcional)

Para ejecutar la API fuera de Docker, con la base de datos en Docker:

```bash
docker compose up -d db
go run ./cmd/api
```

MySQL queda accesible en `127.0.0.1:3307`, que es el valor de `DB_PORT` en `.env.example`.

## Modelo de datos

| Campo | Tipo | Restricciones |
|---|---|---|
| `id` | número | Clave primaria, autoincremental |
| `name` | texto | Obligatorio, máximo 100 caracteres |
| `surname` | texto | Obligatorio, máximo 100 caracteres |
| `email` | texto | Obligatorio, formato válido y único |
| `created_at` | fecha | Automático |
| `updated_at` | fecha | Automático |

## Endpoints

Base: `http://localhost:8080`

| Método | URL | Descripción | Éxito |
|---|---|---|---|
| GET | `/health` | Estado del servicio | 200 |
| GET | `/api/v1/users` | Lista todos los usuarios | 200 |
| GET | `/api/v1/users/{id}` | Obtiene un usuario | 200 |
| POST | `/api/v1/users` | Crea un usuario | 201 |
| PUT | `/api/v1/users/{id}` | Modifica un usuario | 200 |
| DELETE | `/api/v1/users/{id}` | Borra un usuario | 204 |

En `POST` y `PUT` el cuerpo es:

```json
{
  "name": "Ana",
  "surname": "Lopez",
  "email": "ana@example.com"
}
```

### Ejemplos

```bash
# Create
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana","surname":"Lopez","email":"ana@example.com"}'

# List
curl http://localhost:8080/api/v1/users

# Get one
curl http://localhost:8080/api/v1/users/1

# Update
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana","surname":"Garcia","email":"ana@example.com"}'

# Delete
curl -X DELETE http://localhost:8080/api/v1/users/1
```

Respuesta de ejemplo:

```json
{
  "id": 1,
  "name": "Ana",
  "surname": "Lopez",
  "email": "ana@example.com",
  "created_at": "2026-11-26T15:59:30Z",
  "updated_at": "2026-11-26T15:59:30Z"
}
```

### Errores

Todos los errores devuelven `{"error": "mensaje"}`.

| Código | Cuándo ocurre |
|---|---|
| 400 | Datos no válidos (campo vacío, email mal formado, JSON incorrecto o `id` no numérico) |
| 404 | El usuario no existe |
| 409 | El email ya está en uso |
| 413 | El cuerpo de la petición supera el límite (10 KB) |
| 429 | Demasiadas peticiones desde la misma IP |
| 500 | Error interno (el detalle solo se guarda en el log) |

## Decisiones de diseño

- **MySQL** por ser una base de datos relacional habitual en entornos profesionales, y porque permite un `docker-compose` con dos servicios independientes.
- **GORM** para reducir código repetitivo y poder centrarse en la arquitectura y la seguridad.
- **Capas separadas con interfaces** (repositorio y servicio) para que cada parte tenga una única responsabilidad y sea fácil de probar.
- **`UserInput` separado de `User`** para que el cliente no pueda modificar campos como `id` o las fechas.
- **Configuración por variables de entorno** (`.env`), sin credenciales en el código ni en Git.
- **Dockerfile multi-stage** con un usuario sin privilegios, para una imagen pequeña y más segura.

## Seguridad

El análisis de vulnerabilidades, las medidas implementadas y las mejoras pendientes están en [SECURITY.md](SECURITY.md).