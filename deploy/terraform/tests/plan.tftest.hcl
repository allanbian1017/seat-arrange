# What must stay true whatever changes here. Runs without a Google account: terraform test

mock_provider "google" {}

variables {
  project = "test"
  region  = "us-west1"
  zone    = "us-west1-b"
  machine = "seats"
}

run "free_and_closed" {
  command = plan

  assert {
    condition     = google_compute_instance.seats.machine_type == "e2-micro" && one(one(google_compute_instance.seats.boot_disk).initialize_params).type == "pd-standard" && one(one(google_compute_instance.seats.boot_disk).initialize_params).size <= 30
    error_message = "The machine is no longer in the free tier."
  }
  assert {
    condition     = one(one(google_compute_instance.seats.network_interface).access_config).network_tier == "STANDARD"
    error_message = "Traffic must use the Standard network tier."
  }
  assert {
    condition     = google_compute_firewall.maintenance.source_ranges == toset(["35.235.240.0/20"]) && one(google_compute_firewall.maintenance.allow).ports == tolist(["22"])
    error_message = "Only Google's gateway may reach the machine, and only its maintenance port."
  }
  assert {
    condition     = google_project_iam_member.server_uses_database.role == "roles/datastore.user"
    error_message = "The server may use the database and nothing else."
  }
  assert {
    condition     = google_firestore_database.charts.point_in_time_recovery_enablement == "POINT_IN_TIME_RECOVERY_DISABLED" && google_firestore_database.charts.delete_protection_state == "DELETE_PROTECTION_ENABLED"
    error_message = "The database keeps no old copies, and cannot be deleted by mistake."
  }
}
