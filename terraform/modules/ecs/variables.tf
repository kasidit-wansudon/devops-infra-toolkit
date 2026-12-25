# -----------------------------------------------------------------------------
# ECS Module Variables
# -----------------------------------------------------------------------------

variable "cluster_name" {
  description = "Name of the ECS cluster"
  type        = string
}

variable "environment" {
  description = "Environment name (e.g., staging, production)"
  type        = string
}

variable "vpc_id" {
  description = "ID of the VPC where the ECS cluster will be deployed"
  type        = string
}

variable "public_subnet_ids" {
  description = "Public subnets for the load balancer"
  type        = list(string)
}

variable "private_subnet_ids" {
  description = "Private subnets for the tasks"
  type        = list(string)
}

variable "certificate_arn" {
  description = "ACM certificate for HTTPS, in the region of the load balancer. Empty: plain HTTP only"
  type        = string
  default     = ""
}

variable "environment_variables" {
  description = "Environment variables of the container"
  type        = map(string)
  default     = {}
}

variable "secrets" {
  description = "Environment variables from Secrets Manager: name => ARN, or ARN:key:: for one key"
  type        = map(string)
  default     = {}
}

variable "container_image" {
  description = "Docker image URI for the container (e.g., 123456789.dkr.ecr.us-east-1.amazonaws.com/app:latest)"
  type        = string
}

variable "container_port" {
  description = "Port the container listens on"
  type        = number
  default     = 8080
}

variable "cpu" {
  description = "CPU units for the Fargate task (256, 512, 1024, 2048, 4096)"
  type        = number
  default     = 256

  validation {
    condition     = contains([256, 512, 1024, 2048, 4096], var.cpu)
    error_message = "CPU must be one of: 256, 512, 1024, 2048, 4096."
  }
}

variable "memory" {
  description = "Memory (MiB) for the Fargate task"
  type        = number
  default     = 512

  validation {
    condition     = contains([512, 1024, 2048, 3072, 4096, 5120, 6144, 7168, 8192, 16384, 30720], var.memory)
    error_message = "Memory must be a valid Fargate memory value."
  }
}

variable "desired_count" {
  description = "Desired number of running tasks"
  type        = number
  default     = 2
}

variable "health_check_path" {
  description = "HTTP path for ALB health checks"
  type        = string
  default     = "/healthz"
}
