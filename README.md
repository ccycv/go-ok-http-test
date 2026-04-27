# go-ok-http-test

Tiny Go HTTP image that serves plain HTTP on port 80 and always returns:

```text
ok
```

It does not use nginx, TLS, or access logging.

## Image

The GitHub Actions workflow publishes:

```text
ghcr.io/ccycv/go-ok-http-test:latest
```

## Run

```bash
docker run --rm -p 8080:80 ghcr.io/ccycv/go-ok-http-test:latest
curl http://127.0.0.1:8080/
```
