terraform {
  required_providers {
    kubernetes = {
      source = "hashicorp/kubernetes"
      version = "~> 2.35"
    }
    aws = {
      source = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}
variable "image" { type = string }
variable "target" { type = string }
variable "hourly_usd" { type = number }
variable "monthly_budget" { type = number }
variable "email" { type = string }
provider "kubernetes" { config_path = "~/.kube/config" }
resource "aws_budgets_budget" "monthly" {
  name = "cloudops-monthly"
  budget_type = "COST"
  limit_amount = tostring(var.monthly_budget)
  limit_unit = "USD"
  time_unit = "MONTHLY"
  notification {
    comparison_operator = "GREATER_THAN"
    threshold = 80
    threshold_type = "PERCENTAGE"
    notification_type = "ACTUAL"
    subscriber_email_addresses = [var.email]
  }
}
resource "kubernetes_deployment_v1" "monitor" {
  metadata { name = "cloudops" }
  spec {
    replicas = 1
    selector { match_labels = { app = "cloudops" } }
    template {
      metadata {
        labels = { app = "cloudops" }
        annotations = { "prometheus.io/scrape" = "true", "prometheus.io/port" = "9091" }
      }
      spec {
        automount_service_account_token = false
        container {
          name = "monitor"
          image = var.image
          port { container_port = 9091 }
          env {
            name = "TARGET"
            value = var.target
          }
          env {
            name = "HOURLY_USD"
            value = tostring(var.hourly_usd)
          }
          readiness_probe {
            http_get {
              path = "/health"
              port = 9091
            }
          }
          resources {
            requests = { cpu = "20m", memory = "32Mi" }
            limits = { cpu = "200m", memory = "96Mi" }
          }
        }
      }
    }
  }
}
