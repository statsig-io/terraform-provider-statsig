# suffix keeps names unique per run in the shared Console project.
variable "suffix" {
  type = string
}

resource "statsig_tag" "example" {
  name        = "New Tag ${var.suffix}"
  description = "A short description of what this tag is used for."
  is_core     = false
}
