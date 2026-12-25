# -----------------------------------------------------------------------------
# VPC Module Outputs
# -----------------------------------------------------------------------------

output "vpc_id" {
  description = "The ID of the VPC"
  value       = aws_vpc.main.id
}

output "public_subnet_ids" {
  description = "List of public subnet IDs"
  value       = aws_subnet.public[*].id
}

output "private_subnet_ids" {
  description = "List of private subnet IDs"
  value       = aws_subnet.private[*].id
}

output "nat_gateway_ips" {
  description = "Public IP addresses from which the private subnets reach the internet"
  value       = aws_eip.nat[*].public_ip
}

output "default_security_group_id" {
  description = "ID of the default security group for the VPC"
  value       = aws_default_security_group.default.id
}
