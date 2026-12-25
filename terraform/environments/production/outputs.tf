# -----------------------------------------------------------------------------
# Production Environment Outputs
# Aggregated outputs from all modules for use by other systems and CI/CD.
# -----------------------------------------------------------------------------

# --- VPC ---

output "vpc_id" {
  description = "ID of the production VPC"
  value       = module.vpc.vpc_id
}

output "public_subnet_ids" {
  description = "List of public subnet IDs"
  value       = module.vpc.public_subnet_ids
}

output "private_subnet_ids" {
  description = "List of private subnet IDs"
  value       = module.vpc.private_subnet_ids
}

output "nat_gateway_ips" {
  description = "Public IPs of the NAT gateways"
  value       = module.vpc.nat_gateway_ips
}

# --- ECS ---

output "ecs_cluster_id" {
  description = "ID of the ECS cluster"
  value       = module.ecs.cluster_id
}

output "ecs_service_name" {
  description = "Name of the ECS service"
  value       = module.ecs.service_name
}

output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer"
  value       = module.ecs.alb_dns_name
}

output "task_definition_arn" {
  description = "ARN of the ECS task definition"
  value       = module.ecs.task_definition_arn
}

# --- RDS ---

output "rds_endpoint" {
  description = "Connection endpoint for the RDS instance"
  value       = module.rds.endpoint
}

output "rds_port" {
  description = "Port the RDS instance listens on"
  value       = module.rds.port
}

output "rds_db_name" {
  description = "Name of the default database"
  value       = module.rds.db_name
}

output "rds_secret_arn" {
  description = "Secrets Manager secret with the database user and password"
  value       = module.rds.secret_arn
}

# --- Redis ---

output "redis_endpoint" {
  description = "DNS endpoint of the Redis cluster"
  value       = module.redis.endpoint
}

output "redis_port" {
  description = "Port the Redis cluster listens on"
  value       = module.redis.port
}

# --- S3-CDN ---

output "cdn_bucket_arn" {
  description = "ARN of the S3 assets bucket"
  value       = module.s3_cdn.bucket_arn
}

output "cloudfront_domain_name" {
  description = "Domain name of the CloudFront distribution"
  value       = module.s3_cdn.cloudfront_domain_name
}

output "cloudfront_distribution_id" {
  description = "ID of the CloudFront distribution"
  value       = module.s3_cdn.cloudfront_distribution_id
}
