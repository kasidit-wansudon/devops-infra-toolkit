# -----------------------------------------------------------------------------
# Redis Module Variables
# -----------------------------------------------------------------------------

variable "cluster_id" {
  description = "Unique identifier for the Redis cluster"
  type        = string

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]*$", var.cluster_id))
    error_message = "Cluster ID must start with a lowercase letter and contain only lowercase letters, numbers, and hyphens."
  }
}

variable "node_type" {
  description = "ElastiCache node instance type (e.g., cache.t3.micro, cache.r6g.large)"
  type        = string
  default     = "cache.t3.micro"
}

variable "num_cache_nodes" {
  description = "Number of cache nodes in the cluster"
  type        = number
  default     = 1

  validation {
    condition     = var.num_cache_nodes >= 1
    error_message = "At least 1 cache node is required."
  }
}

variable "engine_version" {
  description = "Redis engine version (e.g., 7.0, 7.1)"
  type        = string
  default     = "7.1"
}

variable "vpc_id" {
  description = "ID of the VPC where the Redis cluster will be deployed"
  type        = string
}

variable "subnet_ids" {
  description = "List of subnet IDs for the ElastiCache subnet group"
  type        = list(string)

  validation {
    condition     = length(var.subnet_ids) >= 1
    error_message = "At least 1 subnet ID is required."
  }
}

variable "environment" {
  description = "Environment name (e.g., staging, production)"
  type        = string
}

variable "port" {
  description = "Port number for Redis connections"
  type        = number
  default     = 6379
}
