# Types that hold state

Deleting or replacing these loses data unless a backup exists. Treat as high risk.

| Cloud | Types |
| --- | --- |
| AWS | aws_db_instance, aws_rds_cluster, aws_s3_bucket, aws_ebs_volume, aws_kms_key, aws_dynamodb_table, aws_efs_file_system, aws_elasticache_cluster, aws_opensearch_domain, aws_redshift_cluster, aws_secretsmanager_secret |
| Azure | azurerm_mssql_database, azurerm_mssql_server, azurerm_postgresql_flexible_server, azurerm_storage_account, azurerm_managed_disk, azurerm_key_vault, azurerm_cosmosdb_account |
| GCP | google_sql_database_instance, google_storage_bucket, google_compute_disk, google_kms_crypto_key, google_bigquery_dataset, google_spanner_instance |

A deleted KMS key can make data in other services unreadable.

## Common causes of a replacement

- Changing an immutable attribute: engine, availability zone, name used as an identifier, encryption key.
- Renaming a resource block without a `moved` block: Terraform plans a delete and a create.
- A provider upgrade that changes a default.

## Guards

- `lifecycle { prevent_destroy = true }` makes the plan fail instead of deleting.
- `moved { from = ... to = ... }` turns a rename into a state move.
- `create_before_destroy` shows as create then delete in the plan; it is still a replacement.
