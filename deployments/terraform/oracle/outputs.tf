output "public_ip" {
  description = "Public IPv4 address of the Oracle Always Free VM"
  value       = oci_core_instance.vikram_api.public_ip
}

output "hotel_domain_nip_io" {
  description = "Free HTTPS domain you can use for HOTEL_DOMAIN in .env"
  value       = "${oci_core_instance.vikram_api.public_ip}.nip.io"
}

output "api_base_url" {
  description = "Set this as VITE_API_BASE_URL in GitHub Repo Variables"
  value       = "https://${oci_core_instance.vikram_api.public_ip}.nip.io/api/v1"
}

output "ssh_command" {
  description = "SSH into the provisioned VM"
  value       = "ssh ubuntu@${oci_core_instance.vikram_api.public_ip}"
}
