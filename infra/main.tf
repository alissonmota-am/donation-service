################################################################################
# Senha do banco (gerada pelo Terraform; fica no state e no Secrets Manager)
# Sem caracteres especiais para nao quebrar a URL de conexao.
################################################################################
resource "random_password" "db" {
  length  = 24
  special = false
}

################################################################################
# RDS PostgreSQL (+ secret com a DATABASE_URL no Secrets Manager)
################################################################################
module "rds" {
  source = "git::https://github.com/alissonmota-am/iac-hackaton.git//modules/rds?ref=modules-v1.0.0"

  project_name               = var.project_name
  vpc_id                     = data.terraform_remote_state.platform.outputs.vpc_id
  subnet_ids                 = data.terraform_remote_state.platform.outputs.private_subnet_ids
  eks_node_security_group_id = data.terraform_remote_state.platform.outputs.eks_node_security_group_id
  engine_version             = var.db_engine_version
  instance_class             = var.db_instance_class
  db_name                    = var.db_name
  username                   = var.db_username
  password                   = random_password.db.result
}

################################################################################
# SQS (+ dead-letter queue)
################################################################################
module "sqs" {
  source = "git::https://github.com/alissonmota-am/iac-hackaton.git//modules/sqs?ref=modules-v1.0.0"

  queue_name = var.queue_name
}
