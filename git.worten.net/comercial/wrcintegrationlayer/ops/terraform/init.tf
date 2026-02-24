## This is a GENERATED file and leave as is, pretty please
variable "environment" {
  type = string
}

variable "aws_region" {
  type = string
}

variable "execution_role" {
  type = string
}

variable "profile" {
  type    = string
  default = ""
}

terraform {
  backend "s3" {
    region  = "eu-west-3"
    encrypt = true
  }
}

provider "aws" {
  region = var.aws_region

  assume_role {
    role_arn = var.execution_role
  }
}



