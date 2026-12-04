# suffix keeps names unique per run in the shared Console project.
variable "suffix" {
  type = string
}

resource "statsig_unit_id_type" "example" {
  name        = "test_unit_id_type_${var.suffix}"
  description = "A test unit ID type"
}
