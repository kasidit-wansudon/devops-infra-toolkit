# -----------------------------------------------------------------------------
# RDS Module Outputs
# -----------------------------------------------------------------------------

output "endpoint" {
  description = "Connection endpoint for the RDS instance"
  value       = aws_db_instance.main.endpoint
}

output "address" {
  description = "Host name of the RDS instance, without the port"
  value       = aws_db_instance.main.address
}

output "secret_arn" {
  description = "Secrets Manager secret with the keys username and password"
  value       = aws_db_instance.main.master_user_secret[0].secret_arn
}

output "port" {
  description = "Port the RDS instance is listening on"
  value       = aws_db_instance.main.port
}

output "db_name" {
  description = "Name of the default database"
  value       = aws_db_instance.main.db_name
}

output "instance_id" {
  description = "The RDS instance identifier"
  value       = aws_db_instance.main.id
}
