module "system" {
  source         = "git::git@git.worten.net:digital/terraform-modules//darwin-system"
  name           = var.system
  repo           = "digital/backend/wrcintegrationlayer"
  environment    = var.environment
  deploy_profile = var.profile

  developer_policy_arns = [
    aws_iam_policy.developer_policy.arn
  ]

  developer_user_arns = [
    "arn:aws:iam::377476640997:user/lorenzofreitas",
     "arn:aws:iam::377476640997:user/juliofilho",
  ]
}

data "aws_iam_policy_document" "developer_policy_doc" {
  statement {
    actions = [
      "iam:PassRole",
    ]
    resources = [
      "arn:aws:iam::${data.aws_caller_identity.account.account_id}:role/wrcintlayer-${var.environment}-ecs-role",
    ]
  }

  statement {
    actions = [
      "ecs:CreateTaskSet",
      "ecs:UpdateContainerInstancesState",
      "ecs:UpdateService",
      "ecs:UpdateServicePrimaryTaskSet",
      "ecs:UpdateTaskSet",
      "ecs:ListTaskDefinitionFamilies",
      "ecs:ListTaskDefinitions",
      "ecs:RunTask",
      "ecs:StartTask",
      "ecs:StopTask",
      "ecs:SubmitTaskStateChange",
      "ecs:DescribeTasks",
    ]
    resources = [
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:service/${var.ecs_cluster_name}/wrcintlayer*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:service/${var.ecs_cluster_name}/wrcintlayer**",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:service/${var.ecs_cluster_name}/wrcintlayer-*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:service/${var.ecs_cluster_name}/wrcintlayer-**",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task/wrcintlayer*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task/wrcintlayer**",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task/wrcintlayer-*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task/wrcintlayer-**",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task-definition/wrcintlayer*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task-definition/wrcintlayer**",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task-definition/wrcintlayer-*",
      "arn:aws:ecs:${var.aws_region}:${data.aws_caller_identity.account.account_id}:task-definition/wrcintlayer-**",

    ]
  }
}

resource "aws_iam_policy" "developer_policy" {
  name   = "wrcintlayer-ci-${var.environment}-policy"
  policy = data.aws_iam_policy_document.developer_policy_doc.json
}
