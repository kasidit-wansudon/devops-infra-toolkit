# Creates the environment in a simulated AWS, so no account is needed:
#   terraform init -backend=false && terraform test

mock_provider "aws" {
  mock_data "aws_vpc" {
    defaults = { cidr_block = "10.0.0.0/16" }
  }
  mock_resource "aws_db_instance" {
    defaults = {
      master_user_secret = [{
        secret_arn    = "arn:aws:secretsmanager:us-east-1:123456789012:secret:db-abc"
        secret_status = "active"
        kms_key_id    = "k"
      }]
    }
  }
  mock_resource "aws_iam_role" {
    defaults = { arn = "arn:aws:iam::123456789012:role/mock" }
  }
  mock_resource "aws_lb" {
    defaults = { arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/mock/1" }
  }
  mock_resource "aws_lb_target_group" {
    defaults = { arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/mock/1" }
  }
  mock_resource "aws_cloudwatch_log_group" {
    defaults = { arn = "arn:aws:logs:us-east-1:123456789012:log-group:mock" }
  }
}

run "environment" {
  command = apply

  assert {
    condition     = length(module.vpc.nat_gateway_ips) == 2
    error_message = "Production needs a NAT gateway in every zone."
  }

  assert {
    condition     = output.rds_secret_arn == "arn:aws:secretsmanager:us-east-1:123456789012:secret:db-abc"
    error_message = "The database password has to come from Secrets Manager."
  }
}
