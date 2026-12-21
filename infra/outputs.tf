output "db_endpoint" {
  description = "Endpoint do RDS"
  value       = module.rds.endpoint
}

output "db_secret_name" {
  description = "Secret no Secrets Manager com a DATABASE_URL (usar no ExternalSecret)"
  value       = module.rds.secret_name
}

output "queue_url" {
  description = "URL da fila SQS (AWS_SQS_URL)"
  value       = module.sqs.queue_url
}

output "queue_arn" {
  description = "ARN da fila SQS"
  value       = module.sqs.queue_arn
}
