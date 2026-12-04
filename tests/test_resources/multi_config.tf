# suffix keeps names unique per run in the shared Console project.
variable "suffix" {
  type = string
}

resource "statsig_gate" "simple_gate_a" {
  name        = "simple_gate_a_${var.suffix}"
  description = "A short description of what this Gate is used for."
  is_enabled  = true
  id_type     = "userID"
  rules = [
    {
      name            = "All Conditions"
      pass_percentage = 10
      conditions = [
        {
          type = "public"
        }
      ]
    }
  ]
}

resource "statsig_gate" "simple_gate_b" {
  name        = "simple_gate_b_${var.suffix}"
  description = "A short description of what this Gate is used for."
  is_enabled  = true
  id_type     = "userID"
}


resource "statsig_experiment" "simple_experiment" {
  name        = "simple_experiment_${var.suffix}"
  description = "A short description of what this Experiment is used for."
  id_type     = "userID"
  allocation  = 10
  groups = [{
    name             = "Test"
    size             = 50
    parameter_values = { a_string = "test" }
    }, {
    name             = "Control"
    size             = 50
    parameter_values = { a_string = "control" }
  }]
}

output "gates" {
  value = [
    statsig_gate.simple_gate_a,
    statsig_gate.simple_gate_b
  ]
}

output "experiments" {
  value = [
    statsig_experiment.simple_experiment
  ]
}
