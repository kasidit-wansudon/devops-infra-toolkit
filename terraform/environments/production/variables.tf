# -----------------------------------------------------------------------------
# Production Environment Variables
# -----------------------------------------------------------------------------

variable "aws_region" {
  description = "AWS region for production resources"
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Project name used for resource naming"
  type        = string
}

# --- VPC ---

variable "vpc_cidr" {
  description = "CIDR block for the production VPC"
  type        = string
}

variable "public_subnet_cidrs" {
  description = "CIDR blocks for public subnets"
  type        = list(string)
}

variable "private_subnet_cidrs" {
  description = "CIDR blocks for private subnets"
  type        = list(string)
}

variable "availability_zones" {
  description = "Availability zones for the production environment"
  type        = list(string)
}

# --- ECS ---

variable "container_image" {
  description = "Docker image URI for the application container"
  type        = string
}

variable "container_port" {
  description = "Port the container listens on"
  type        = number
  default     = 8080
}

variable "health_check_path" {
  description = "Health check endpoint path"
  type        = string
  default     = "/healthz"
}

variable "alb_certificate_arn" {
  description = "ACM certificate for the load balancer (empty: HTTP only)"
  type        = string
  default     = ""
}

# --- RDS ---

variable "rds_engine_version" {
  description = "PostgreSQL engine version"
  type        = string
  default     = "16"
}

variable "db_name" {
  description = "Name of the default database"
  type        = string
}

variable "db_username" {
  description = "Master username for the database"
  type        = string
}


# --- Redis ---

variable "redis_engine_version" {
  description = "Redis engine version"
  type        = string
  default     = "7.1"
}

# --- S3-CDN ---

variable "cdn_domain_name" {
  description = "Custom domain name for CDN (leave empty to skip)"
  type        = string
  default     = ""
}

variable "acm_certificate_arn" {
  description = "ARN of the ACM certificate for HTTPS"
  type        = string
  default     = ""
}

variable "allowed_origins" {
  description = "Allowed CORS origins for the S3 bucket"
  type        = list(string)
  default     = []
}
