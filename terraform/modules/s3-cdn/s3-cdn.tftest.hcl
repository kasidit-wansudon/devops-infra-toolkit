mock_provider "aws" {
  mock_resource "aws_cloudfront_distribution" {
    defaults = { arn = "arn:aws:cloudfront::123456789012:distribution/MOCK" }
  }
  mock_resource "aws_s3_bucket" {
    defaults = { arn = "arn:aws:s3:::assets" }
  }
}

variables {
  bucket_name = "assets"
  environment = "staging"
}

run "only_this_distribution_reads_the_bucket" {
  assert {
    condition = (
      jsondecode(aws_s3_bucket_policy.main.policy).Statement[0].Condition.StringEquals["AWS:SourceArn"]
      == aws_cloudfront_distribution.main.arn
    )
    error_message = "The bucket policy has to name the distribution."
  }
}

run "domain_without_certificate" {
  command = plan
  variables {
    domain_name = "cdn.example.com"
  }
  expect_failures = [var.acm_certificate_arn]
}

run "certificate_from_another_region" {
  command = plan
  variables {
    domain_name         = "cdn.example.com"
    acm_certificate_arn = "arn:aws:acm:eu-west-1:123456789012:certificate/1"
  }
  expect_failures = [var.acm_certificate_arn]
}
