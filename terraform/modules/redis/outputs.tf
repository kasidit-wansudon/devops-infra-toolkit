# -----------------------------------------------------------------------------
# Redis Module Outputs
# -----------------------------------------------------------------------------

output "endpoint" {
  description = "DNS endpoint of the Redis cluster"
  value       = aws_elasticache_replication_group.main.primary_endpoint_address
}

output "port" {
  description = "Port the Redis cluster is listening on"
  value       = aws_elasticache_replication_group.main.port
}
