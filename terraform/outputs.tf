# -----------------------------------------------------------------------------
# Root Outputs
# These outputs provide a reference for the key resource identifiers
# and endpoints produced by the infrastructure modules. In practice,
# each environment directory (staging/, production/) defines its own
# outputs that reference the modules directly.
# -----------------------------------------------------------------------------

# --- VPC ---

output "vpc_id" {
  description = "ID of the VPC"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

output "public_subnet_ids" {
  description = "List of public subnet IDs"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

output "private_subnet_ids" {
  description = "List of private subnet IDs"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

# --- ECS ---

output "ecs_cluster_id" {
  description = "ID of the ECS cluster"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

# --- RDS ---

output "rds_endpoint" {
  description = "Connection endpoint for the RDS instance"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

# --- Redis ---

output "redis_endpoint" {
  description = "DNS endpoint of the Redis cluster"
  value       = "Defined per environment — see environments/*/outputs.tf"
}

# --- S3-CDN ---

output "cloudfront_domain_name" {
  description = "Domain name of the CloudFront distribution"
  value       = "Defined per environment — see environments/*/outputs.tf"
}
