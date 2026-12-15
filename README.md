# gopportunities

A simple job opportunities API built in Go for practical study of the language and common concepts in REST API development.

This project was created by following the [Arthur 404 dev](https://www.youtube.com/@Arthur404dev/videos) tutorial series, especially the video [How to Create a REST API in Go](https://youtu.be/wyEYpX5U4Vg) *(the video is in Portuguese)*, and was adapted during implementation. The goal was not to build a production-ready application, but to practice Go by writing the code step by step and understanding the structure of an API.

The project is based on Arthur404dev's [gopportunities repository](https://github.com/arthur404dev/gopportunities). A few parts were adjusted according to the tools and configuration used during my studies.

## Technologies

- [Go](https://go.dev/)
- [Gin](https://gin-gonic.com/) - HTTP routing
- [GORM](https://gorm.io/) - database communication
- [SQLite](https://sqlite.org/) - local database
- [Swagger](https://swagger.io/) - API documentation and testing
- `net/http` - HTTP status codes

## Features

- Create a job opportunity
- List all opportunities
- Find an opportunity by ID
- Update an opportunity by ID
- Delete an opportunity by ID
- Validate request body data
- Persist records in SQLite

## Project structure

```text
.
├── config/           # Database and logger configuration
├── db/               # Local SQLite database
├── docs/             # Swagger-generated documentation
├── handler/          # HTTP handlers and validation
├── router/           # Server and route initialization
├── schemas/          # Application models
├── main.go           # Application entry point
├── go.mod            # Project dependencies
└── go.sum            # Dependency checksums
```

## Prerequisites

- [Go](https://go.dev/dl/) installed
- A C compiler available in `PATH`, required for SQLite integration with CGO on Windows
- Optional: [Postman](https://www.postman.com/) or another API testing tool

## Running locally

From the project root, run:

```bash
go mod tidy
go run main.go
```

On the first run, the project creates `db/main.db`, if it does not exist, and runs the automatic migration for the opportunities table.

The API starts at:

```text
http://localhost:8080
```

## Endpoints

All operations use the `/api/v1` prefix.

| Method | Endpoint | Description |
| --- | --- | --- |
| `POST` | `/api/v1/opportunity` | Create an opportunity |
| `GET` | `/api/v1/opportunities` | List all opportunities |
| `GET` | `/api/v1/opportunity?id=1` | Find an opportunity by ID |
| `PUT` | `/api/v1/opportunity?id=1` | Update an opportunity by ID |
| `DELETE` | `/api/v1/opportunity?id=1` | Delete an opportunity by ID |

## Using Swagger

With the application running, open:

```text
http://localhost:8080/swagger/index.html
```

Swagger allows you to inspect the endpoints, request and response models, and send requests directly from the browser.

Generated documentation files are available in the `docs/` directory.

## Using Postman

In Postman, create a `POST` request to:

```text
http://localhost:8080/api/v1/opportunity
```

Set the `Content-Type` header to `application/json` and send a body in this format:

```json
{
  "role": "Go Developer",
  "company": "Example Company",
  "location": "Remote",
  "remote": true,
  "link": "https://example.com/jobs/go",
  "salary": 8000
}
```

Examples of the other operations:

```text
GET    http://localhost:8080/api/v1/opportunities
GET    http://localhost:8080/api/v1/opportunity?id=1
PUT    http://localhost:8080/api/v1/opportunity?id=1
DELETE http://localhost:8080/api/v1/opportunity?id=1
```

For an update, send only the fields that need to be changed:

```json
{
  "salary": 9000,
  "remote": false
}
```

## Notes

- The database is local and uses `db/main.db`.
- This repository represents a study project and may be expanded in the future with tests, authentication, additional validation, or another database.
