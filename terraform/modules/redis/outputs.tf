# -----------------------------------------------------------------------------
# Redis Module Outputs
# -----------------------------------------------------------------------------

output "endpoint" {
  description = "DNS endpoint of the Redis cluster"
  value       = aws_elasticache_cluster.main.cache_nodes[0].address
}

output "port" {
  description = "Port the Redis cluster is listening on"
  value       = aws_elasticache_cluster.main.port
}

output "configuration_endpoint" {
  description = "Configuration endpoint for the Redis cluster"
  value       = aws_elasticache_cluster.main.configuration_endpoint
}
