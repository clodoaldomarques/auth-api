resource "aws_dynamodb_table" "AuthTenants" {
  name         = "AuthTenants"
  billing_mode = "PROVISIONED"

  read_capacity  = 5
  write_capacity = 5

  hash_key = "client_id"

  attribute {
    name = "client_id"
    type = "S"
  }

  tags = {
    Name        = "AuthTenants"
    Environment = "Development"
    Project     = "LedgerSystem"
  }
}

output "dynamodb_table_arn" {
  value = aws_dynamodb_table.AuthTenants.arn
}

output "dynamodb_table_name" {
  value = aws_dynamodb_table.AuthTenants.name
}
