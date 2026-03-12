# -----------------------------------------------------------------------------
# Staging Environment
# Uses smaller instances, single NAT gateway, and reduced redundancy
# to minimize costs while maintaining a production-like architecture.
# -----------------------------------------------------------------------------

terraform {
  required_version = ">= 1.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = {
      Environment = "staging"
      Project     = var.project_name
      ManagedBy   = "terraform"
    }
  }
}

# -----------------------------------------------------------------------------
# VPC — network foundation with 2 AZs
# -----------------------------------------------------------------------------
module "vpc" {
  source = "../../modules/vpc"

  vpc_cidr             = var.vpc_cidr
  environment          = "staging"
  project_name         = var.project_name
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  availability_zones   = var.availability_zones
}

# -----------------------------------------------------------------------------
# ECS — Fargate cluster with minimal resources for staging workloads
# -----------------------------------------------------------------------------
module "ecs" {
  source = "../../modules/ecs"

  cluster_name      = var.project_name
  environment       = "staging"
  vpc_id            = module.vpc.vpc_id
  subnet_ids        = module.vpc.private_subnet_ids
  container_image   = var.container_image
  container_port    = var.container_port
  cpu               = 256
  memory            = 512
  desired_count     = 1
  health_check_path = var.health_check_path
}

# -----------------------------------------------------------------------------
# RDS — PostgreSQL with minimal instance, no multi-AZ for cost savings
# -----------------------------------------------------------------------------
module "rds" {
  source = "../../modules/rds"

  identifier              = var.project_name
  engine_version          = var.rds_engine_version
  instance_class          = "db.t3.micro"
  allocated_storage       = 20
  db_name                 = var.db_name
  username                = var.db_username
  password                = var.db_password
  vpc_id                  = module.vpc.vpc_id
  subnet_ids              = module.vpc.private_subnet_ids
  environment             = "staging"
  multi_az                = false
  backup_retention_period = 3
}

# -----------------------------------------------------------------------------
# Redis — single-node cache for staging
# -----------------------------------------------------------------------------
module "redis" {
  source = "../../modules/redis"

  cluster_id      = var.project_name
  node_type       = "cache.t3.micro"
  num_cache_nodes = 1
  engine_version  = var.redis_engine_version
  vpc_id          = module.vpc.vpc_id
  subnet_ids      = module.vpc.private_subnet_ids
  environment     = "staging"
  port            = 6379
}

# -----------------------------------------------------------------------------
# S3-CDN — static assets with US/EU-only CDN distribution
# -----------------------------------------------------------------------------
module "s3_cdn" {
  source = "../../modules/s3-cdn"

  bucket_name         = "${var.project_name}-staging-assets"
  environment         = "staging"
  domain_name         = var.cdn_domain_name
  acm_certificate_arn = var.acm_certificate_arn
  price_class         = "PriceClass_100"
  allowed_origins     = var.allowed_origins
}
