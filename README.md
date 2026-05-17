# Echo API Template

Minimal AppThrust template for Echo API.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t echo-api .
docker run --rm -p 8080:8080 echo-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```
