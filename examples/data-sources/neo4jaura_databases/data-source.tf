data "neo4jaura_databases" "this" {
  organization_id = neo4jaura_instance.this.organization_id
  project_id      = neo4jaura_instance.this.project_id
  instance_id     = neo4jaura_instance.this.instance_id
}

output "databases" {
  value = data.neo4jaura_databases.this.databases
}
