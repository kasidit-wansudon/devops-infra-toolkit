# __NAME__

```bash
cp .env.example .env
make test
make docker-run     # http://localhost:8080/healthz
```

Add your routes in `main.go`.

Metrics for Prometheus are on port 9090 at `/metrics`.
