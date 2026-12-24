# Everything the site needs in Google Cloud. deploy/setup.sh runs this with the values from deploy/settings.
# Cloudflare, Google sign-in and the budget are set up by hand; see docs/google-cloud.md.

terraform {
  required_version = ">= 1.9"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.12"
    }
  }
}

variable "project" { type = string }
variable "region" { type = string }
variable "zone" { type = string }
variable "machine" { type = string }

provider "google" {
  project = var.project
  region  = var.region
  zone    = var.zone
}

resource "google_project_service" "used" {
  for_each           = toset(["cloudresourcemanager", "compute", "firestore", "iam", "iap", "oslogin"])
  service            = "${each.key}.googleapis.com"
  disable_on_destroy = false
}

# --- Database

# No backups and no point-in-time recovery: they would keep deleted student data for longer.
resource "google_firestore_database" "charts" {
  name                              = "(default)"
  location_id                       = var.region
  type                              = "FIRESTORE_NATIVE"
  point_in_time_recovery_enablement = "POINT_IN_TIME_RECOVERY_DISABLED"
  delete_protection_state           = "DELETE_PROTECTION_ENABLED"
  depends_on                        = [google_project_service.used]

  # Every chart is in here, so no change to these files may ever delete it.
  lifecycle { prevent_destroy = true }
}

# Never searched, so indexing them would only cost money.
resource "google_firestore_field" "not_indexed" {
  for_each   = toset(["charts/students", "charts/seats", "charts/locked", "rounds/students", "rounds/queue"])
  database   = google_firestore_database.charts.name
  collection = split("/", each.key)[0]
  field      = split("/", each.key)[1]
  index_config {}
}

# --- Account of the server. It may use the database and nothing else

resource "google_service_account" "server" {
  account_id   = "seats-server"
  display_name = "Seating chart server"
  depends_on   = [google_project_service.used]
}

resource "google_project_iam_member" "server_uses_database" {
  project = var.project
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.server.email}"
}

# --- Network. Only Google's own sign-in gateway can reach the machine, and only for maintenance

resource "google_compute_network" "seats" {
  name                    = "seats"
  auto_create_subnetworks = false
  depends_on              = [google_project_service.used]
}

resource "google_compute_subnetwork" "seats" {
  name          = "seats"
  network       = google_compute_network.seats.id
  region        = var.region
  ip_cidr_range = "10.10.0.0/28"
}

resource "google_compute_firewall" "maintenance" {
  name          = "seats-maintenance"
  network       = google_compute_network.seats.id
  direction     = "INGRESS"
  source_ranges = ["35.235.240.0/20"]
  allow {
    protocol = "tcp"
    ports    = ["22"]
  }
}

# --- Machine. Free only as an e2-micro with a standard disk of at most 30 GB, in a US region

resource "google_compute_instance" "seats" {
  name                      = var.machine
  zone                      = var.zone
  machine_type              = "e2-micro"
  allow_stopping_for_update = true
  metadata                  = { enable-oslogin = "TRUE" }

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-13"
      type  = "pd-standard"
      size  = 30
    }
  }

  network_interface {
    subnetwork = google_compute_subnetwork.seats.id
    access_config { network_tier = "STANDARD" }
  }

  service_account {
    email  = google_service_account.server.email
    scopes = ["https://www.googleapis.com/auth/datastore"]
  }

  shielded_instance_config {
    enable_secure_boot          = true
    enable_vtpm                 = true
    enable_integrity_monitoring = true
  }

  # Debian updates itself. A newer image must not replace a machine that works.
  lifecycle { ignore_changes = [boot_disk[0].initialize_params[0].image] }
}
