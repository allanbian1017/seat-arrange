# What must stay true whatever changes here. Runs without a Google or Cloudflare account: terraform test

mock_provider "google" {}
mock_provider "cloudflare" {
  mock_data "cloudflare_zone" {
    defaults = { status = "active" }
  }
  mock_data "cloudflare_bot_management" {
    defaults = { is_robots_txt_managed = true, ai_bots_migration_opt_out = true }
  }
}

variables {
  project = "test"
  region  = "us-west1"
  zone    = "us-west1-b"
  machine = "seats"
  domain  = "example.com"
  host    = "api-seat.example.com"

  domain_settings = true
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
  assert {
    condition     = cloudflare_zero_trust_tunnel_cloudflared.seats.tunnel_secret == null
    error_message = "The tunnel's secret must not be set here. It would be readable in the state file."
  }
  assert {
    condition     = cloudflare_dns_record.seats.name == "api-seat.example.com" && cloudflare_dns_record.seats.proxied && cloudflare_zero_trust_tunnel_cloudflared_config.seats.config.ingress[0].hostname == "api-seat.example.com"
    error_message = "Only the server's own address may lead to the tunnel."
  }
  assert {
    condition     = { for name, setting in cloudflare_zone_setting.domain : name => setting.value } == { rocket_loader = "off", always_online = "off", always_use_https = "on" }
    error_message = "These are the only settings of the whole domain that may change."
  }
  assert {
    condition     = !cloudflare_bot_management.off[0].fight_mode && cloudflare_bot_management.off[0].is_robots_txt_managed && cloudflare_bot_management.off[0].ai_bots_migration_opt_out
    error_message = "Of the bot settings, only Bot Fight Mode may change. The others stay as they are."
  }
}

run "domain_left_alone" {
  command = plan
  variables { domain_settings = false }

  assert {
    condition     = length(cloudflare_zone_setting.domain) == 0 && length(cloudflare_bot_management.off) == 0
    error_message = "With DOMAIN_SETTINGS=no, nothing may change for the whole domain."
  }
}

run "domain_not_ready" {
  command = plan
  override_data {
    target = data.cloudflare_zone.domain
    values = { status = "pending" }
  }
  expect_failures = [data.cloudflare_zone.domain]
}
