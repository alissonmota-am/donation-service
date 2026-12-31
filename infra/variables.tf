variable "aws_region" {
  description = "Regiao AWS"
  type        = string
}

variable "project_name" {
  description = "Prefixo dos recursos deste servico (ex.: ngo-service-dev)"
  type        = string
}

# Remote State da plataforma
variable "platform_state_bucket" {
  description = "Bucket S3 onde esta o state da plataforma"
  type        = string
}

variable "platform_state_key" {
  description = "Key do state da plataforma no S3"
  type        = string
}

# Banco de dados
variable "db_engine_version" {
  description = "Versao do PostgreSQL no RDS"
  type        = string
}

variable "db_instance_class" {
  description = "Classe da instancia RDS"
  type        = string
}

variable "db_name" {
  description = "Nome do banco de dados"
  type        = string
}

variable "db_username" {
  description = "Usuario master do banco"
  type        = string
}

# Fila de eventos
variable "queue_name" {
  description = "Nome da fila SQS de eventos de doacao"
  type        = string
}

variable "environment" {
  description = "Valor da tag obrigatoria Environment (em minusculo)"
  type        = string
  default     = "production"

  validation {
    condition     = contains(["production", "staging", "development"], var.environment)
    error_message = "environment deve ser production, staging ou development."
  }
}
