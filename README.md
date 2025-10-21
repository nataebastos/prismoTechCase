# Prismo Tech Case

## Dependencies

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)
- [Golang](https://go.dev/doc/install)
- [Make](https://www.gnu.org/software/make/)

# How to run

The project is configured to run with Docker Compose. So you must have Docker and Docker Compose installed on your machine.

```bash
make up
```

After the project is up and running you can access the Swagger UI at http://localhost:8080/swagger/index.html

There is also a Jaeger UI at http://localhost:16686/


# Development

## How to generate docs

To generate docs you must have the following tools installed on your machine:

```
go install github.com/swaggo/swag/cmd/swag@latest
go install github.com/golang/mock/mockgen@latest
```

```bash
make generate
```

## How to run tests


```bash
make test
```

## How to run integration tests

To run tests you must have Docker installed on your machine.

```bash
make integration-test
```

## How to run load tests

To run load tests you must have Docker installed on your machine.

```bash
make load-test
```
