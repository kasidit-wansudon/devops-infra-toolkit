# -----------------------------------------------------------------------------
# Redis Module
# Creates an ElastiCache Redis cluster with subnet group, security group,
# and parameter group for caching and session storage.
# -----------------------------------------------------------------------------

terraform {
  required_version = ">= 1.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 5.0"
    }
  }
}

# -----------------------------------------------------------------------------
# Local values
# -----------------------------------------------------------------------------
locals {
  common_tags = {
    Environment = var.environment
    ManagedBy   = "terraform"
  }

  name_prefix = "${var.cluster_id}-${var.environment}"
}

# -----------------------------------------------------------------------------
# Data sources
# -----------------------------------------------------------------------------
data "aws_vpc" "selected" {
  id = var.vpc_id
}

# -----------------------------------------------------------------------------
# ElastiCache Subnet Group — defines which subnets Redis nodes can use
# -----------------------------------------------------------------------------
resource "aws_elasticache_subnet_group" "main" {
  name        = "${local.name_prefix}-subnet-group"
  description = "Subnet group for ${local.name_prefix} Redis cluster"
  subnet_ids  = var.subnet_ids

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-subnet-group"
  })
}

# -----------------------------------------------------------------------------
# Security Group — restricts access to Redis port from within the VPC
# -----------------------------------------------------------------------------
resource "aws_security_group" "redis" {
  name        = "${local.name_prefix}-redis-sg"
  description = "Security group for ${local.name_prefix} Redis cluster"
  vpc_id      = var.vpc_id

  ingress {
    description = "Redis access from within VPC"
    from_port   = var.port
    to_port     = var.port
    protocol    = "tcp"
    cidr_blocks = [data.aws_vpc.selected.cidr_block]
  }

  egress {
    description = "Allow all outbound traffic"
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-redis-sg"
  })
}

# -----------------------------------------------------------------------------
# Parameter Group — custom Redis parameters for tuning
# -----------------------------------------------------------------------------
resource "aws_elasticache_parameter_group" "main" {
  name        = "${local.name_prefix}-params"
  family      = "redis${split(".", var.engine_version)[0]}"
  description = "Custom parameter group for ${local.name_prefix}"

  # Eviction policy: remove least recently used keys when memory is full
  parameter {
    name  = "maxmemory-policy"
    value = "allkeys-lru"
  }

  # Enable keyspace notifications for cache invalidation patterns
  parameter {
    name  = "notify-keyspace-events"
    value = "Ex"
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-params"
  })
}

# -----------------------------------------------------------------------------
# ElastiCache Redis Cluster
# -----------------------------------------------------------------------------
resource "aws_elasticache_cluster" "main" {
  cluster_id           = local.name_prefix
  engine               = "redis"
  engine_version       = var.engine_version
  node_type            = var.node_type
  num_cache_nodes      = var.num_cache_nodes
  port                 = var.port
  parameter_group_name = aws_elasticache_parameter_group.main.name
  subnet_group_name    = aws_elasticache_subnet_group.main.name
  security_group_ids   = [aws_security_group.redis.id]

  # Maintenance and snapshots
  maintenance_window       = "sun:05:00-sun:06:00"
  snapshot_window          = "03:00-04:00"
  snapshot_retention_limit = var.environment == "production" ? 7 : 1

  # Notifications
  notification_topic_arn = null

  # Auto minor version upgrades
  auto_minor_version_upgrade = true

  # Apply changes immediately in non-production environments
  apply_immediately = var.environment != "production"

  tags = merge(local.common_tags, {
    Name = local.name_prefix
  })
}
