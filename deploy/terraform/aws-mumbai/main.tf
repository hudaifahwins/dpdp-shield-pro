terraform {
  required_version = ">= 1.6.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "ap-south-1" # AWS Mumbai for India DPDP / ABDM / RBI residency
}

variable "cluster_name" {
  type    = string
  default = "rakshak-dpdp-mumbai"
}

variable "db_password" {
  type      = string
  sensitive = true
}

resource "aws_vpc" "rakshak" {
  cidr_block           = "10.42.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true
  tags                 = { Name = "${var.cluster_name}-vpc", Compliance = "DPDP-2025" }
}

resource "aws_subnet" "private_a" {
  vpc_id            = aws_vpc.rakshak.id
  cidr_block        = "10.42.1.0/24"
  availability_zone = "ap-south-1a"
  tags              = { Name = "${var.cluster_name}-private-a" }
}

resource "aws_subnet" "private_b" {
  vpc_id            = aws_vpc.rakshak.id
  cidr_block        = "10.42.2.0/24"
  availability_zone = "ap-south-1b"
  tags              = { Name = "${var.cluster_name}-private-b" }
}

resource "aws_kms_key" "rakshak_cmk" {
  description             = "Customer-managed KMS key for RDS PostgreSQL 16 storage encryption at rest (ap-south-1)"
  deletion_window_in_days = 30
  enable_key_rotation     = true
}

# Provisioned for external log-shipper / cron export of Rule 6 CSV audit archives (not written directly by the Go binary).
resource "aws_s3_bucket" "rule6_worm_archive" {
  bucket              = "${var.cluster_name}-rule6-worm-archive"
  object_lock_enabled = true
}

resource "aws_s3_bucket_object_lock_configuration" "rule6_worm_lock" {
  bucket = aws_s3_bucket.rule6_worm_archive.id
  rule {
    default_retention {
      mode = "COMPLIANCE"
      days = 365
    }
  }
}

resource "aws_db_subnet_group" "rakshak_db" {
  name       = "${var.cluster_name}-db-subnets"
  subnet_ids = [aws_subnet.private_a.id, aws_subnet.private_b.id]
}

resource "aws_db_instance" "postgres16" {
  identifier             = "${var.cluster_name}-pg16"
  engine                 = "postgres"
  engine_version         = "16.4"
  instance_class         = "db.t4g.medium"
  allocated_storage      = 100
  storage_encrypted      = true
  kms_key_id             = aws_kms_key.rakshak_cmk.arn
  db_name                = "rakshak"
  username               = "rakshak"
  password               = var.db_password
  db_subnet_group_name   = aws_db_subnet_group.rakshak_db.name
  publicly_accessible    = false
  skip_final_snapshot    = false
  backup_retention_period = 14
}
