module "worker-worten-orders" {
  source         = "git::git@git.worten.net:digital/terraform-modules//darwin-component-worker"
  system         = var.system
  name           = "worker-sales-o3"
  environment    = var.environment
  cluster        = var.ecs_cluster
  log_group      = "logs-systems"
  container_name = "worker"
}

module "worker-worten-pos-transactions" {
  source         = "git::git@git.worten.net:digital/terraform-modules//darwin-component-worker"
  system         = var.system
  name           = "worker-sales-pos-transactions"
  environment    = var.environment
  cluster        = var.ecs_cluster
  log_group      = "logs-systems"
  container_name = "worker"
}

