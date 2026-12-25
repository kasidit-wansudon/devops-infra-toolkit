# devops-infra-toolkit

Three things for running small services, each usable on its own:

- **`cli/`** – `infra-cli`, a Go program that deploys containers to Docker hosts over SSH and goes back to the old version if the new one does not get healthy. It also checks health, shows logs, runs PostgreSQL migrations, keeps encrypted secrets and creates new Go projects.
- **`terraform/`** – AWS modules (VPC, ECS Fargate behind a load balancer, RDS PostgreSQL, Redis, S3 with CloudFront) and two environments that use them.
- **`monitoring/`** – Prometheus, Alertmanager, Loki, Alloy and Grafana with dashboards and alerts, for Docker Compose.

**State:** a portfolio project, started in March 2026. The CLI and the monitoring files are tested as described below. The Terraform code is validated and tested against a simulated AWS; it has **never been applied to a real account**.

## infra-cli

Needs Go 1.26 to build. `deploy` and `logs` need the `docker` command.

```bash
cd cli
go build -o infra-cli .
```

Describe your services in `.infra-cli.yaml`, in the current or the home directory. Use one file per environment and choose it with `--config`:

```yaml
services:
  api:
    image: ghcr.io/you/api
    host: ssh://deploy@server1     # leave out for the local Docker
    ports: ["8080:8080"]
    env: ["LOG_LEVEL=info"]
    env_file: api.env              # secrets go here
    health_url: http://server1:8080/healthz
```

| Command | What it does |
|---|---|
| `infra-cli deploy --service api --tag v1.2.0` | pulls the image, replaces the container, waits for `health_url`; goes back and fails if it stays unhealthy. `--dry-run` prints the Docker commands |
| `infra-cli health [api ...]` | checks some or all services, fails if one is not healthy |
| `infra-cli logs api --since 10m --follow` | shows the logs of the container |
| `infra-cli migrate status`, `up`, `down` | runs `000001_name.up.sql` / `.down.sql` files from `--dir`; the database comes from `DATABASE_URL` |
| `infra-cli secrets set NAME --key-file infra.key < value` | stores a secret in `.infra-secrets.json`, encrypted with AES-256-GCM; also `get`, `list`, `delete` |
| `infra-cli init my-service --template microservice` | creates a Go project with tests, Dockerfile and Compose file; `api` is the other template |

SSH uses your own `~/.ssh/config`, keys and known hosts. A deployment stops the old container before it starts the new one, so the service is away for a few seconds.

## Monitoring

```bash
cd monitoring
cp .env.example .env     # set the Grafana password
docker compose up -d     # Grafana: http://localhost:3000, user admin
```

- Your services: copy `prometheus/targets/services.yml.example` to `services.yml`. The API dashboard and the alerts expect the metrics `http_requests_total` (label `status`), `http_request_duration_seconds` and `http_requests_in_flight`; the `microservice` template has them.
- Slack: put an incoming webhook address into `secrets/slack_webhook_url`. Telegram and e-mail are prepared as comments in `alertmanager/config.yml`.
- Logs of all containers arrive in Loki by themselves. The numbers of the machine and its log files need Linux; on a Mac you see those of Docker's virtual machine.

All ports are bound to `localhost`.

## Terraform

Needs Terraform 1.9 or later.

```bash
cd terraform/environments/staging
terraform init -backend=false && terraform test   # no AWS account needed

# for real: change backend.tf (state bucket and lock table must exist) and terraform.tfvars
terraform init && terraform plan
```

Staging and production differ in size: production has a NAT gateway per zone, a standby database, a Redis replica and three tasks. Applying either costs money every hour, mainly for the NAT gateways, the load balancer, the database and Redis.

Worth knowing:

- The database password is created by AWS and stays in Secrets Manager. The container gets it as `DATABASE_PASSWORD`, next to `DATABASE_HOST`, `DATABASE_USER` and `REDIS_URL`.
- Without `alb_certificate_arn` the load balancer only speaks HTTP.
- There is no automatic scaling, no web application firewall and no read replica.

## Tests

```bash
cd cli && go vet ./... && go test ./...
cd terraform/environments/production && terraform init -backend=false && terraform test   # same in modules/ecs and modules/s3-cdn
promtool check config monitoring/prometheus/prometheus.yml
promtool test rules monitoring/prometheus/alert_rules_test.yml
```

The migration test needs an empty PostgreSQL database in `TEST_DATABASE_URL` and is skipped without it. `deploy` is tested with a stand-in for the `docker` command.

## License

[MIT](LICENSE)
