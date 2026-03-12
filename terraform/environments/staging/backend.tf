# -----------------------------------------------------------------------------
# Staging Backend Configuration
# Stores Terraform state in S3 with DynamoDB locking for safe collaboration.
# -----------------------------------------------------------------------------

terraform {
  backend "s3" {
    bucket         = "myapp-terraform-state"
    key            = "staging/terraform.tfstate"
    region         = "us-east-1"
    encrypt        = true
    dynamodb_table = "terraform-state-lock"
  }
}
