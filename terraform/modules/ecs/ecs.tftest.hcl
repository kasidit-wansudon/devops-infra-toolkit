mock_provider "aws" {
  mock_resource "aws_iam_role" {
    defaults = { arn = "arn:aws:iam::123456789012:role/mock" }
  }
  mock_resource "aws_lb" {
    defaults = { arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/mock/1" }
  }
  mock_resource "aws_lb_target_group" {
    defaults = { arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/mock/1" }
  }
}

variables {
  cluster_name       = "shop"
  environment        = "staging"
  vpc_id             = "vpc-1"
  public_subnet_ids  = ["subnet-public-a", "subnet-public-b"]
  private_subnet_ids = ["subnet-private-a", "subnet-private-b"]
  container_image    = "example/shop:v1"
}

run "http_only" {
  assert {
    condition     = aws_lb.main.subnets == toset(["subnet-public-a", "subnet-public-b"])
    error_message = "A load balancer for the internet has to be in the public subnets."
  }

  assert {
    condition     = aws_ecs_service.main.network_configuration[0].subnets == toset(["subnet-private-a", "subnet-private-b"])
    error_message = "The tasks belong in the private subnets."
  }

  assert {
    condition     = length(aws_security_group.alb.ingress) == 1 && length(aws_lb_listener.https) == 0
    error_message = "Without a certificate port 443 stays closed."
  }

  assert {
    condition     = length(aws_iam_role_policy.read_secrets) == 0
    error_message = "Without secrets there is nothing to read."
  }
}

run "with_certificate_and_secrets" {
  variables {
    certificate_arn = "arn:aws:acm:us-east-1:123456789012:certificate/1"
    secrets = {
      USER     = "arn:aws:secretsmanager:us-east-1:123456789012:secret:db-abc:username::"
      PASSWORD = "arn:aws:secretsmanager:us-east-1:123456789012:secret:db-abc:password::"
    }
  }

  assert {
    condition     = aws_lb_listener.http.default_action[0].type == "redirect"
    error_message = "With a certificate, HTTP has to redirect to HTTPS."
  }

  assert {
    condition = jsondecode(aws_iam_role_policy.read_secrets[0].policy).Statement[0].Resource == [
      "arn:aws:secretsmanager:us-east-1:123456789012:secret:db-abc"
    ]
    error_message = "The role needs access to the secret as a whole, once."
  }
}
