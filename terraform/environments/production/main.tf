# -----------------------------------------------------------------------------
# Production Environment
# Uses larger instances, multi-AZ deployments, higher replica counts,
# and enhanced monitoring for maximum reliability and performance.
# -----------------------------------------------------------------------------

terraform {
  required_version = ">= 1.9"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = {
      Environment = "production"
      Project     = var.project_name
      ManagedBy   = "terraform"
    }
  }
}

# -----------------------------------------------------------------------------
# VPC — network foundation with 2 AZs for high availability
# -----------------------------------------------------------------------------
module "vpc" {
  source = "../../modules/vpc"

  vpc_cidr             = var.vpc_cidr
  environment          = "production"
  project_name         = var.project_name
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  availability_zones   = var.availability_zones
  single_nat_gateway   = false
}

# -----------------------------------------------------------------------------
# ECS — Fargate cluster with production-grade resources and scaling
# -----------------------------------------------------------------------------
module "ecs" {
  source = "../../modules/ecs"

  cluster_name       = var.project_name
  environment        = "production"
  vpc_id             = module.vpc.vpc_id
  public_subnet_ids  = module.vpc.public_subnet_ids
  private_subnet_ids = module.vpc.private_subnet_ids
  certificate_arn    = var.alb_certificate_arn
  container_image    = var.container_image
  container_port     = var.container_port
  cpu                = 1024
  memory             = 2048
  desired_count      = 3
  health_check_path  = var.health_check_path

  environment_variables = {
    DATABASE_HOST = module.rds.address
    DATABASE_PORT = tostring(module.rds.port)
    DATABASE_NAME = module.rds.db_name
    REDIS_URL     = "rediss://${module.redis.endpoint}:${module.redis.port}/0"
  }

  secrets = {
    DATABASE_USER     = "${module.rds.secret_arn}:username::"
    DATABASE_PASSWORD = "${module.rds.secret_arn}:password::"
  }
}

# -----------------------------------------------------------------------------
# RDS — PostgreSQL with multi-AZ, larger instance, and extended backups
# -----------------------------------------------------------------------------
module "rds" {
  source = "../../modules/rds"

  identifier              = var.project_name
  engine_version          = var.rds_engine_version
  instance_class          = "db.r6g.large"
  allocated_storage       = 100
  db_name                 = var.db_name
  username                = var.db_username
  vpc_id                  = module.vpc.vpc_id
  subnet_ids              = module.vpc.private_subnet_ids
  environment             = "production"
  multi_az                = true
  backup_retention_period = 14
}

# -----------------------------------------------------------------------------
# Redis — larger node type for production caching workloads
# -----------------------------------------------------------------------------
module "redis" {
  source = "../../modules/redis"

  cluster_id      = var.project_name
  node_type       = "cache.r6g.large"
  num_cache_nodes = 2
  engine_version  = var.redis_engine_version
  vpc_id          = module.vpc.vpc_id
  subnet_ids      = module.vpc.private_subnet_ids
  environment     = "production"
  port            = 6379
}

# -----------------------------------------------------------------------------
# S3-CDN — static assets with global CDN distribution and custom domain
# -----------------------------------------------------------------------------
module "s3_cdn" {
  source = "../../modules/s3-cdn"

  bucket_name         = "${var.project_name}-production-assets"
  environment         = "production"
  domain_name         = var.cdn_domain_name
  acm_certificate_arn = var.acm_certificate_arn
  price_class         = "PriceClass_All"
  allowed_origins     = var.allowed_origins
}
