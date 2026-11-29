terraform import neo4jaura_database.this <organization_id>,<project_id>,<instance_id>,<database_name>

# A replica: add the ID of the database it replicates from, which the Aura API does not return.
terraform import neo4jaura_database.replica <organization_id>,<project_id>,<instance_id>,<database_name>,<replicate_from_database_id>
