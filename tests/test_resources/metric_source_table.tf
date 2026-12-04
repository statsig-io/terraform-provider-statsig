# suffix keeps names unique per run in the shared Console project.
variable "suffix" {
  type = string
}

resource "statsig_metric_source" "table" {
  name         = "table_metric_source_${var.suffix}"
  description  = "A short description of this metric source."
  is_read_only = false
  source_type  = "table"
  table_name   = "`shoppy-sales.kenny_dev.shoppy-events`"
  sql          = ""
  custom_field_mapping = [
    {
      formula = "price_usd/100"
      key     = "price_usd_cents"
    }
  ]
  id_type_mapping = [
    {
      statsig_unit_id = "userID"
      column          = "user_id"
    }
  ]
  timestamp_column = "ts"
  tags             = ["test-tag"]
}
