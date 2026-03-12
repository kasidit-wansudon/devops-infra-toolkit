<p align="center">
  <h1 align="center">devops-infra-toolkit</h1>
</p>

<p align="center">
  <strong>Production Infrastructure Toolkit — Terraform + Go CLI + Monitoring Stack</strong>
</p>

<p align="center">
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22"></a>
  <a href="https://www.terraform.io/"><img src="https://img.shields.io/badge/Terraform-1.6+-7B42BC?style=flat-square&logo=terraform&logoColor=white" alt="Terraform 1.6+"></a>
  <a href="https://prometheus.io/"><img src="https://img.shields.io/badge/Prometheus-Monitoring-E6522C?style=flat-square&logo=prometheus&logoColor=white" alt="Prometheus"></a>
  <a href="https://www.docker.com/"><img src="https://img.shields.io/badge/Docker-Container-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=flat-square" alt="MIT License"></a>
</p>

---

A batteries-included infrastructure toolkit for deploying, monitoring, and managing production workloads on AWS. It combines a powerful Go CLI, battle-tested Terraform modules, and a pre-configured observability stack (Prometheus, Grafana, Loki) into a single, cohesive workflow.

## Architecture

```
                          devops-infra-toolkit
                          ====================

  +------------------+        +-----------------------------------------+
  |                  |        |          Cloud Infrastructure           |
  |   infra-cli      |        |               (AWS)                     |
  |   (Go binary)   |        |                                         |
  |                  |  deploy|   +-------+   +-------+   +--------+   |
  |  +-----------+   +------->|   |  VPC  |   |  ECS  |   |  RDS   |   |
  |  | deploy    |   |        |   +---+---+   +---+---+   +----+---+   |
  |  | health    |   |        |       |           |             |      |
  |  | logs      |   |        |   +---+---+   +---+---+   +----+---+  |
  |  | migrate   |   |        |   | Redis |   |S3/CDN |   | Secrets|  |
  |  | secrets   |   |        |   +-------+   +-------+   +--------+  |
  |  | init      |   |        |                                        |
  |  +-----------+   |        +--------------------+--------------------+
  |                  |                             |
  +--------+---------+                             |
           |                                       |
           | terraform apply                       | metrics / logs
           |                                       |
  +--------v---------+        +--------------------v--------------------+
  |                  |        |        Monitoring Stack                 |
  |  Terraform       |        |                                         |
  |  Modules         |        |  +------------+  +---------+  +------+ |
  |                  |        |  | Prometheus  |  | Grafana |  | Loki | |
  |  - vpc           |        |  | (metrics)   |  | (dash)  |  |(logs)| |
  |  - ecs           |        |  +------------+  +---------+  +------+ |
  |  - rds           |        |                                         |
  |  - redis         |        +------------------+-----------+----------+
  |  - s3-cdn        |                           |           |
  +------------------+                     Alerts/Dashboards/Queries
           |
           | provisions via
           v
  +------------------+
  |  Docker Compose  |
  |  (local dev /    |
  |   monitoring)    |
  +------------------+
```

## Features

### Go CLI Tool (`infra-cli`)

- [x] Single binary, zero external dependencies at runtime
- [x] Deploy services to ECS with blue/green and rolling strategies
- [x] Real-time health checks with configurable thresholds
- [x] Stream and query logs from CloudWatch and Loki
- [x] Run database migrations with rollback support
- [x] Manage secrets through AWS Secrets Manager
- [x] Initialize new project scaffolds from templates
- [x] JSON and table output formats for CI/CD integration
- [x] Dry-run mode for all destructive operations

### Terraform Modules

- [x] Production-ready VPC with public/private subnets and NAT gateways
- [x] ECS Fargate cluster with auto-scaling and service discovery
- [x] RDS PostgreSQL/MySQL with automated backups and read replicas
- [x] ElastiCache Redis cluster with failover
- [x] S3 + CloudFront CDN for static asset delivery
- [x] All modules follow AWS Well-Architected Framework best practices
- [x] Fully parameterized with sensible defaults

### Monitoring Stack

- [x] Prometheus for metrics collection and alerting rules
- [x] Grafana with pre-built dashboards for ECS, RDS, and Redis
- [x] Loki for centralized log aggregation
- [x] Alertmanager integration with Slack, PagerDuty, and email
- [x] Docker Compose for local development and testing
- [x] Persistent storage volumes for data retention

### CI/CD Workflows

- [x] GitHub Actions pipeline for build, test, and release
- [x] Automated Terraform plan on pull requests
- [x] Infrastructure drift detection on schedule
- [x] Go binary cross-compilation for Linux, macOS, and Windows
- [x] Container image build and push to ECR
- [x] Semantic versioning with automated changelog

## CLI Commands Reference

| Command | Description | Example |
|---------|-------------|---------|
| `deploy` | Deploy a service to the target ECS cluster with the specified strategy. Supports blue/green and rolling deployments. | `infra-cli deploy --service api --env production --strategy blue-green` |
| `health` | Run health checks against all services in an environment and report status. Returns non-zero exit code if any check fails. | `infra-cli health --env staging --timeout 30s --output json` |
| `logs` | Stream or query logs from CloudWatch or Loki. Supports filtering by service, time range, and log level. | `infra-cli logs --service api --since 1h --level error --follow` |
| `migrate` | Execute database migrations against the target RDS instance. Supports up, down, and status commands with dry-run. | `infra-cli migrate --env production --direction up --dry-run` |
| `secrets` | Manage application secrets stored in AWS Secrets Manager. Supports get, set, list, and rotate operations. | `infra-cli secrets set --env production --key DB_PASSWORD --from-stdin` |
| `init` | Scaffold a new infrastructure project from built-in templates. Creates directory structure, Terraform files, and CI config. | `infra-cli init --template microservice --name order-service` |

## Terraform Modules

| Module | Description |
|--------|-------------|
| `vpc` | Multi-AZ VPC with public and private subnets, NAT gateways, VPC flow logs, and configurable CIDR ranges. Includes network ACLs and security group scaffolds. |
| `ecs` | ECS Fargate cluster with service auto-scaling, Application Load Balancer, service discovery via Cloud Map, and task definition management. Supports spot capacity providers. |
| `rds` | RDS PostgreSQL or MySQL instance with Multi-AZ deployment, automated backups, encryption at rest, parameter groups, and optional read replicas. Includes monitoring and alerting. |
| `redis` | ElastiCache Redis cluster with replication group, automatic failover, encryption in transit and at rest, and configurable maintenance windows. Supports Redis 7.x features. |
| `s3-cdn` | S3 bucket with CloudFront distribution for static asset delivery. Includes Origin Access Control, cache policies, WAF integration, and custom domain support with ACM certificates. |

## Quick Start

### Prerequisites

- Go 1.22 or later
- Terraform 1.6 or later
- Docker and Docker Compose
- AWS CLI configured with appropriate credentials
- An AWS account with permissions for VPC, ECS, RDS, and related services

### 1. Clone the Repository

```bash
git clone https://github.com/your-org/devops-infra-toolkit.git
cd devops-infra-toolkit
```

### 2. Build the CLI

```bash
cd cli
go build -o infra-cli ./cmd/infra-cli
sudo mv infra-cli /usr/local/bin/

# Verify installation
infra-cli --version
```

### 3. Deploy the Monitoring Stack

```bash
cd monitoring
docker compose up -d

# Access Grafana at http://localhost:3000 (admin/admin)
# Access Prometheus at http://localhost:9090
```

### 4. Initialize a New Project

```bash
infra-cli init --template microservice --name my-service
cd my-service
```

### 5. Run Terraform

```bash
cd terraform/environments/staging

terraform init
terraform plan -out=tfplan
terraform apply tfplan
```

### 6. Deploy a Service

```bash
infra-cli deploy \
  --service my-service \
  --env staging \
  --strategy rolling \
  --image 123456789.dkr.ecr.us-east-1.amazonaws.com/my-service:latest
```

### 7. Verify Deployment

```bash
infra-cli health --env staging --output table
infra-cli logs --service my-service --since 5m --follow
```

## Project Structure

```
devops-infra-toolkit/
├── cli/
│   ├── cmd/
│   │   └── infra-cli/
│   │       └── main.go              # CLI entrypoint
│   ├── internal/
│   │   ├── deploy/                   # Deployment logic
│   │   │   ├── bluegreen.go
│   │   │   ├── rolling.go
│   │   │   └── strategy.go
│   │   ├── health/                   # Health check engine
│   │   │   ├── checker.go
│   │   │   └── reporter.go
│   │   ├── logs/                     # Log streaming and queries
│   │   │   ├── cloudwatch.go
│   │   │   └── loki.go
│   │   ├── migrate/                  # Database migration runner
│   │   │   ├── executor.go
│   │   │   └── planner.go
│   │   ├── secrets/                  # Secrets management
│   │   │   └── manager.go
│   │   └── scaffold/                 # Project scaffolding
│   │       └── templates/
│   ├── pkg/
│   │   ├── aws/                      # AWS SDK wrappers
│   │   ├── config/                   # Configuration loading
│   │   └── output/                   # Output formatters (JSON, table)
│   ├── go.mod
│   └── go.sum
├── terraform/
│   ├── modules/
│   │   ├── vpc/
│   │   │   ├── main.tf
│   │   │   ├── variables.tf
│   │   │   └── outputs.tf
│   │   ├── ecs/
│   │   │   ├── main.tf
│   │   │   ├── variables.tf
│   │   │   └── outputs.tf
│   │   ├── rds/
│   │   │   ├── main.tf
│   │   │   ├── variables.tf
│   │   │   └── outputs.tf
│   │   ├── redis/
│   │   │   ├── main.tf
│   │   │   ├── variables.tf
│   │   │   └── outputs.tf
│   │   └── s3-cdn/
│   │       ├── main.tf
│   │       ├── variables.tf
│   │       └── outputs.tf
│   └── environments/
│       ├── staging/
│       │   ├── main.tf
│       │   ├── terraform.tfvars
│       │   └── backend.tf
│       └── production/
│           ├── main.tf
│           ├── terraform.tfvars
│           └── backend.tf
├── monitoring/
│   ├── docker-compose.yml
│   ├── prometheus/
│   │   ├── prometheus.yml
│   │   └── alerts/
│   │       ├── ecs.yml
│   │       ├── rds.yml
│   │       └── redis.yml
│   ├── grafana/
│   │   ├── provisioning/
│   │   │   ├── dashboards/
│   │   │   └── datasources/
│   │   └── dashboards/
│   │       ├── ecs-overview.json
│   │       ├── rds-performance.json
│   │       └── redis-metrics.json
│   └── loki/
│       └── loki-config.yml
├── .github/
│   └── workflows/
│       ├── ci.yml
│       ├── terraform-plan.yml
│       └── release.yml
├── LICENSE
└── README.md
```

## Screenshots

| Grafana Dashboard | Prometheus Alerts |
|:-:|:-:|
| ![Grafana ECS Dashboard](docs/screenshots/grafana-ecs-dashboard.png) | ![Prometheus Alerts](docs/screenshots/prometheus-alerts.png) |

| CLI Deploy Output | CLI Health Check |
|:-:|:-:|
| ![CLI Deploy](docs/screenshots/cli-deploy.png) | ![CLI Health](docs/screenshots/cli-health.png) |

| Terraform Plan | Monitoring Stack |
|:-:|:-:|
| ![Terraform Plan](docs/screenshots/terraform-plan.png) | ![Monitoring Stack](docs/screenshots/monitoring-stack.png) |

## Configuration

The CLI reads configuration from multiple sources in the following order of precedence:

1. Command-line flags (highest priority)
2. Environment variables (prefixed with `INFRA_`)
3. Configuration file (`~/.infra-toolkit/config.yaml`)
4. Project-level config (`.infra-toolkit.yaml` in project root)

Example configuration file:

```yaml
# .infra-toolkit.yaml
defaults:
  region: us-east-1
  environment: staging
  output: table

deploy:
  strategy: rolling
  health_check_timeout: 60s
  rollback_on_failure: true

monitoring:
  prometheus_url: http://localhost:9090
  grafana_url: http://localhost:3000
  loki_url: http://localhost:3100

secrets:
  backend: aws-secrets-manager
  kms_key_alias: alias/infra-toolkit
```

## Contributing

Contributions are welcome and appreciated. To get started:

1. **Fork** the repository and clone your fork locally.
2. **Create a feature branch** from `main`:
   ```bash
   git checkout -b feature/your-feature-name
   ```
3. **Make your changes** and ensure they follow the project conventions:
   - Go code must pass `golangci-lint run`
   - Terraform must pass `terraform fmt -check` and `terraform validate`
   - All new features require tests
4. **Run the test suite**:
   ```bash
   # Go tests
   cd cli && go test ./...

   # Terraform validation
   cd terraform/modules && for d in */; do (cd "$d" && terraform validate); done
   ```
5. **Commit your changes** using conventional commit messages:
   ```
   feat: add support for EKS module
   fix: resolve health check timeout on slow networks
   docs: update CLI command reference
   ```
6. **Open a Pull Request** against `main` with a clear description of your changes.

### Development Setup

```bash
# Install Go dependencies
cd cli && go mod download

# Install linting tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Start local monitoring stack for development
cd monitoring && docker compose up -d

# Run tests with coverage
cd cli && go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## License

This project is licensed under the **MIT License**. See the [LICENSE](./LICENSE) file for the full text.

---

<p align="center">
  Built with care for production workloads.
</p>
