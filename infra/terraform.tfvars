aws_region   = "us-east-1"
project_name = "donation-service-dev"

# Remote State da plataforma (repositorio iac-hackaton)
platform_state_bucket = "solidarytech-terraform-state-344258592914"
platform_state_key    = "platform/dev/terraform.tfstate"

# Banco de dados
db_engine_version = "16.16"
db_instance_class = "db.t3.micro"
db_name           = "donation_db"
db_username       = "postgres"

# Fila de eventos
queue_name = "SolidaryTechDonationQueue"
