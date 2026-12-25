# -----------------------------------------------------------------------------
# S3-CDN Module Variables
# -----------------------------------------------------------------------------

variable "bucket_name" {
  description = "Name of the S3 bucket (must be globally unique)"
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9.-]*[a-z0-9]$", var.bucket_name))
    error_message = "Bucket name must contain only lowercase letters, numbers, hyphens, and periods."
  }
}

variable "environment" {
  description = "Environment name (e.g., staging, production)"
  type        = string
}

variable "domain_name" {
  description = "Custom domain name for the CloudFront distribution (leave empty to skip Route53 record)"
  type        = string
  default     = ""
}

variable "acm_certificate_arn" {
  description = "ARN of the ACM certificate for HTTPS (required if domain_name is set, must be in us-east-1)"
  type        = string
  default     = ""

  validation {
    condition     = (var.domain_name == "") == (var.acm_certificate_arn == "")
    error_message = "Set domain_name and acm_certificate_arn together, or neither."
  }

  validation {
    condition     = var.acm_certificate_arn == "" || startswith(var.acm_certificate_arn, "arn:aws:acm:us-east-1:")
    error_message = "CloudFront only accepts certificates from us-east-1."
  }
}

variable "price_class" {
  description = "CloudFront price class (PriceClass_100 = US/EU, PriceClass_200 = + Asia, PriceClass_All = global)"
  type        = string
  default     = "PriceClass_100"

  validation {
    condition     = contains(["PriceClass_100", "PriceClass_200", "PriceClass_All"], var.price_class)
    error_message = "Price class must be one of: PriceClass_100, PriceClass_200, PriceClass_All."
  }
}

variable "allowed_origins" {
  description = "List of allowed origins for CORS (e.g., ['https://example.com'])"
  type        = list(string)
  default     = []
}
