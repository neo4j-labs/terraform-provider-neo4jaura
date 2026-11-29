resource "neo4jaura_instance" "this" {
  name            = "example-multi-database"
  cloud_provider  = "aws"
  region          = "us-east-1"
  memory          = "4GB"
  storage         = "8GB"
  type            = "business-critical"
  organization_id = var.organization_id
  project_id      = var.project_id
  multi_database  = true
}

resource "neo4jaura_database" "this" {
  organization_id = neo4jaura_instance.this.organization_id
  project_id      = neo4jaura_instance.this.project_id
  instance_id     = neo4jaura_instance.this.instance_id
  name            = "my-database"
}

variable "organization_id" {
  type = string
}

variable "project_id" {
  type = string
}

output "database_id" {
  value = neo4jaura_database.this.database_id
}
