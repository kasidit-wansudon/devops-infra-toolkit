# -----------------------------------------------------------------------------
# Production Environment — Default Variable Values
# -----------------------------------------------------------------------------

aws_region   = "us-east-1"
project_name = "myapp"

# --- VPC ---
vpc_cidr             = "10.1.0.0/16"
public_subnet_cidrs  = ["10.1.1.0/24", "10.1.2.0/24"]
private_subnet_cidrs = ["10.1.10.0/24", "10.1.11.0/24"]
availability_zones   = ["us-east-1a", "us-east-1b"]

# --- ECS ---
container_image   = "123456789012.dkr.ecr.us-east-1.amazonaws.com/myapp:latest"
container_port    = 8080
health_check_path = "/healthz"
# alb_certificate_arn = "arn:aws:acm:us-east-1:123456789012:certificate/..."

# --- RDS ---
rds_engine_version = "16"
db_name            = "myapp_production"
db_username        = "myapp_admin"
# AWS creates the password and keeps it in Secrets Manager

# --- Redis ---
redis_engine_version = "7.1"

# --- S3-CDN ---
cdn_domain_name     = ""
acm_certificate_arn = ""
allowed_origins     = ["https://www.example.com", "https://example.com"]
