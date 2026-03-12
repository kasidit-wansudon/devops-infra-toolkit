# -----------------------------------------------------------------------------
# Production Backend Configuration
# Stores Terraform state in S3 with DynamoDB locking for safe collaboration.
# Uses a separate state key from staging to isolate environments.
# -----------------------------------------------------------------------------

terraform {
  backend "s3" {
    bucket         = "myapp-terraform-state"
    key            = "production/terraform.tfstate"
    region         = "us-east-1"
    encrypt        = true
    dynamodb_table = "terraform-state-lock"
  }
}
