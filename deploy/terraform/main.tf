# Everything the server needs in Google Cloud and Cloudflare. The website is put on Cloudflare by deploy.sh. deploy/setup.sh runs this with the values from
# deploy/settings. Google sign-in and the budget are set up by hand; see docs/infra-setup-guide.md.
# Never put a secret in here or in an output: Terraform keeps every value readable in its state file.

terraform {
  required_version = ">= 1.9"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.12"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 5.30"
    }
  }
}

variable "project" { type = string }
variable "region" { type = string }
variable "zone" { type = string }
variable "machine" { type = string }
variable "domain" { type = string }        # on Cloudflare: example.com
variable "host" { type = string }          # of the server: api-seat.example.com
variable "domain_settings" { type = bool } # may this change settings of the whole domain?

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

provider "cloudflare" {} # reads CLOUDFLARE_API_TOKEN

# --- Database

# No backups and no point-in-time recovery, which cost extra. The site itself never erases anything.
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

# --- Domain. It has to be on Cloudflare already. This only reads it, so Terraform can never delete it

data "cloudflare_zone" "domain" {
  filter = { name = var.domain }
  lifecycle {
    postcondition {
      condition     = self.status == "active"
      error_message = "The domain is not active on Cloudflare yet (its state is ${self.status}). Finish that in the Cloudflare dashboard first."
    }
  }
}

# Settings of the whole domain. Three features break the site: they change its pages, show old copies of them, or
# stop students with a puzzle. Visitors who type an address without https are sent on to the one with it.
# Turning DOMAIN_SETTINGS off later leaves all of them as they are.
resource "cloudflare_zone_setting" "domain" {
  for_each   = var.domain_settings ? { rocket_loader = "off", always_online = "off", always_use_https = "on" } : {}
  zone_id    = data.cloudflare_zone.domain.zone_id
  setting_id = each.key
  value      = each.value
}

# The provider always sends the two other settings too, as "off" unless they are given. So they are read first and stay.
data "cloudflare_bot_management" "now" {
  count   = var.domain_settings ? 1 : 0
  zone_id = data.cloudflare_zone.domain.zone_id
}
resource "cloudflare_bot_management" "off" {
  count                     = var.domain_settings ? 1 : 0
  zone_id                   = data.cloudflare_zone.domain.zone_id
  fight_mode                = false
  is_robots_txt_managed     = data.cloudflare_bot_management.now[0].is_robots_txt_managed
  ai_bots_migration_opt_out = data.cloudflare_bot_management.now[0].ai_bots_migration_opt_out
}

# --- Cloudflare Tunnel and the server's address

# Cloudflare chooses the secret itself, because one chosen here would end up in the state file.
# setup.sh passes the token from Cloudflare to the machine.
resource "cloudflare_zero_trust_tunnel_cloudflared" "seats" {
  account_id = data.cloudflare_zone.domain.account.id
  name       = "seats"
  config_src = "cloudflare"
}

resource "cloudflare_zero_trust_tunnel_cloudflared_config" "seats" {
  account_id = data.cloudflare_zone.domain.account.id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.seats.id
  config = {
    ingress = [
      { hostname = var.host, service = "http://127.0.0.1:8080" },
      { service = "http_status:404" },
    ]
  }
}

resource "cloudflare_dns_record" "seats" {
  zone_id = data.cloudflare_zone.domain.zone_id
  name    = var.host
  type    = "CNAME"
  content = "${cloudflare_zero_trust_tunnel_cloudflared.seats.id}.cfargotunnel.com"
  proxied = true
  ttl     = 1 # automatic
  comment = "Seating chart server, made by Terraform"
}

# Where setup.sh asks Cloudflare for the tunnel's token
output "tunnel" {
  value = "accounts/${data.cloudflare_zone.domain.account.id}/cfd_tunnel/${cloudflare_zero_trust_tunnel_cloudflared.seats.id}"
}
