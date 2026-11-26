# Análisis de seguridad

Este documento recoge las vulnerabilidades que se han analizado en la API, las medidas que ya están implementadas y las limitaciones que quedan pendientes.

## Resumen

| # | Amenaza | Qué podría pasar | Medida | Estado |
|---|---|---|---|---|
| 1 | Denegación de servicio por exceso de peticiones | Un cliente satura la API y deja de responder | Rate limit por IP | Implementado |
| 2 | Cuerpos de petición enormes | Consumo excesivo de memoria | Límite de 10 KB por petición | Implementado |
| 3 | Conexiones lentas (Slowloris) | Conexiones abiertas que agotan los recursos | Timeouts del servidor HTTP | Implementado |
| 4 | IP falsificada | Saltarse el rate limit con una cabecera `X-Forwarded-For` falsa | No confiar en proxies | Implementado |
| 5 | Inyección SQL | Ejecutar consultas no previstas | Consultas parametrizadas con GORM | Implementado |
| 6 | Mass assignment | El cliente modifica campos como `id` o las fechas | `UserInput` separado de `User` | Implementado |
| 7 | Datos de entrada no válidos | Datos corruptos o abusivos en la base de datos | Validación en el servicio | Implementado |
| 8 | Filtración de información en errores | Mostrar detalles internos de la base de datos | Errores 500 genéricos | Implementado |
| 9 | Credenciales expuestas | Contraseñas en el repositorio o en la imagen | `.env` fuera de Git y de Docker | Implementado |
| 10 | Acceso externo a la base de datos | Conexiones a MySQL desde fuera del equipo | Puerto ligado a `127.0.0.1` | Implementado |
| 11 | Compromiso del contenedor | Un fallo da permisos de administrador | Usuario sin privilegios e imagen mínima | Implementado |
| 12 | Respuestas mal interpretadas por el navegador | Sniffing de contenido, incrustación en otras webs | Cabeceras de seguridad | Implementado |
| 13 | Emails duplicados | Datos inconsistentes | Índice único y respuesta 409 | Implementado |

## Medidas implementadas

### 1. Rate limit por IP (DoS)

Cada IP dispone de un "cubo de fichas" (*token bucket*): 5 peticiones por segundo de media y ráfagas de hasta 10. Si se agota, la API responde `429 Too Many Requests` con la cabecera `Retry-After`. Las IP inactivas se eliminan de memoria cada pocos minutos, para que el propio limitador no pueda crecer sin control.

**Prueba realizada:** 30 peticiones seguidas a `/health`. Las 10 primeras devolvieron 200 y las 20 siguientes 429.

### 2. Límite de tamaño del cuerpo

Se rechaza cualquier cuerpo superior a 10 KB, muy por encima de lo que necesita un usuario (tres campos de texto). La API responde `413 Payload Too Large`.

**Prueba realizada:** envío de un cuerpo de 20 KB, rechazado con 413.

### 3. Timeouts del servidor

El servidor HTTP no usa los valores por defecto (sin límite), sino:

- `ReadHeaderTimeout`: 5 s
- `ReadTimeout`: 10 s
- `WriteTimeout`: 10 s
- `IdleTimeout`: 60 s

Así, un cliente que abre una conexión y la mantiene sin enviar datos no puede ocupar recursos indefinidamente.

### 4. No confiar en proxies

Gin, por defecto, confía en cualquier proxy y usa la cabecera `X-Forwarded-For` para saber la IP del cliente. Un atacante podría enviar una IP distinta en cada petición y evitar el rate limit. Con `SetTrustedProxies(nil)` se usa siempre la IP real de la conexión.

### 5. Inyección SQL

Todas las consultas pasan por GORM, que usa sentencias parametrizadas: los valores del usuario nunca se concatenan en el SQL.

### 6. Mass assignment

Las peticiones se leen en `UserInput`, que solo contiene `name`, `surname` y `email`. Aunque el cliente envíe `"id": 1` o `"created_at": ...`, esos campos se ignoran.

### 7. Validación de entrada

El servicio limpia los espacios, pasa el email a minúsculas y comprueba que `name`, `surname` y `email` no estén vacíos, que no superen 100 caracteres (nombre y apellido) y que el email tenga un formato válido. Un dato incorrecto devuelve 400.

### 8. Errores sin información interna

Los errores inesperados devuelven solo `internal server error`. La causa real se guarda en el log del servidor, pero nunca se envía al cliente.

### 9. Gestión de credenciales

- Las contraseñas están en `.env`, que está en `.gitignore` y en `.dockerignore`: no se sube a Git ni se copia dentro de la imagen de Docker.
- `.env.example` incluye los nombres de las variables sin valores.
- En el código no hay contraseñas por defecto.

### 10. Base de datos no expuesta

MySQL publica su puerto solo en `127.0.0.1` (`127.0.0.1:3307`), de modo que no es accesible desde otros equipos de la red. La API se comunica con ella por la red interna de Docker.

### 11. Contenedor reforzado

El `Dockerfile` es *multi-stage*: la imagen final solo contiene el binario compilado sobre Alpine, sin compilador ni código fuente. La API se ejecuta con un usuario sin privilegios (no root) y en modo `release` de Gin. El usuario de MySQL solo tiene permisos sobre su propia base de datos.

### 12. Cabeceras de seguridad

Todas las respuestas incluyen:

- `X-Content-Type-Options: nosniff`: evita que el navegador adivine el tipo de contenido.
- `X-Frame-Options: DENY`: impide incrustar la API en otras páginas.
- `Cache-Control: no-store`: evita que se guarden datos de usuarios en caché.
- `Content-Security-Policy: default-src 'none'`: bloquea la carga de recursos externos.

### 13. Integridad de los datos

El campo `email` tiene un índice único en la base de datos. Un email repetido se rechaza y la API devuelve `409 Conflict`.

## Limitaciones y mejoras pendientes

Estas son las debilidades que se conocen y que no están resueltas. En un entorno real habría que abordarlas antes de publicar la API.

1. **Sin autenticación ni autorización.** Cualquiera que llegue a la API puede leer, modificar o borrar usuarios. Es la carencia más importante. Se resolvería con tokens (JWT) o claves de API y con roles.
2. **Sin HTTPS.** El tráfico viaja sin cifrar. Se solucionaría con un proxy inverso (Nginx o Traefik) que gestione el certificado TLS.
3. **Rate limit en memoria.** Funciona por instancia: con varias réplicas, cada una tendría su propio contador. Habría que usar un almacén compartido (por ejemplo Redis) o limitar en un proxy o API gateway. Además, detrás de un proxy habría que configurar su IP como proxy de confianza.
4. **Sin paginación.** `GET /api/v1/users` devuelve todos los usuarios, lo cual es peligroso con muchos registros. Hay que añadir `limit` y `offset` con un máximo.
5. **Datos personales en los logs.** GORM puede registrar consultas con los valores (por ejemplo, emails) cuando hay errores. Habría que ajustar el nivel y el formato del log.
6. **Gestión de secretos.** Las contraseñas viven en un archivo `.env`. En producción conviene usar *Docker secrets* o un gestor de secretos.
7. **Enumeración de emails.** La respuesta 409 revela que un email ya está registrado. Con autenticación y rate limit el riesgo se reduce, pero existe.
8. **Dependencias y imagen.** No hay análisis automático de vulnerabilidades. Se recomienda `govulncheck` para el código y un escáner de imágenes (como Trivy) en el proceso de integración continua.
9. **Sin tests automáticos ni copias de seguridad.** Habría que añadir pruebas del servicio y del controlador y una política de copias del volumen de MySQL.