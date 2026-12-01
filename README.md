# hello-api

![CI](https://github.com/bananakingisme/hello-api/actions/workflows/ci.yml/badge.svg)
![CD](https://github.com/bananakingisme/hello-api/actions/workflows/cd.yml/badge.svg)

A tiny JSON HTTP service, used to practise CI/CD with GitHub Actions.

| Endpoint | Example response |
|---|---|
| `GET /healthz` | `{"status":"ok"}` |
| `GET /version` | `{"version":"v0.1.0","commit":"1a2b3c4"}` |
| `GET /v1/greet?name=Viktor&lang=cs` | `{"message":"Ahoj, Viktor!"}` |

```sh
make check        # what CI runs: tidy, gofmt, vet, golangci-lint, race tests
make run          # http://localhost:8080
make docker-build docker-run
docker run --rm -p 8080:8080 ghcr.io/bananakingisme/hello-api:edge
```
