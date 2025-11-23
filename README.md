# Sistema de Control Escolar (API REST)

Este proyecto es una API desarrollada en Go para gestionar un sistema escolar. Permite administrar estudiantes, materias y calificaciones, implementando persistencia de datos con SQLite y validación de relaciones.

## Tecnologías
* **Lenguaje:** Go (Golang) 1.22+
* **Base de Datos:** SQLite
* **ORM:** GORM
* **Manejo de Rutas:** Librería estándar `net/http`

## Instalación y Ejecución

1.  Clonar el repositorio o descargar los archivos.
2.  Iniciar el módulo (si es necesario):
    ```bash
    go mod tidy
    ```
3.  Ejecutar el servidor:
    ```bash
    go run main.go
    ```
    El servidor iniciará en `http://localhost:8080`.

## Endpoints 

### Estudiantes
* `POST /api/students` - Crear estudiante.
* `GET /api/students` - Ver lista de estudiantes.
* `GET /api/students/:id` - Ver un estudiante.
* `PUT /api/students/:id` - Actualizar estudiante.
* `DELETE /api/students/:id` - Eliminar estudiante.

### Materias
* `POST /api/subjects` - Crear materia.
* `GET /api/subjects/:id` - Ver materia.
* `PUT /api/subjects/:id` - Actualizar materia.
* `DELETE /api/subjects/:id` - Eliminar materia.

### Calificaciones 
* `POST /api/grades` - Asignar calificación (Requiere ID de estudiante y materia existentes).
* `GET /api/grades/student/:student_id` - Ver historial de calificaciones de un alumno (incluye datos de la materia).

## Ejemplos de Uso (CURL)

**Crear un alumno:**
```bash
curl -X POST http://localhost:8080/api/students -d '{"name": "Juan Perez", "group": "A", "email": "juan@test.com"}'