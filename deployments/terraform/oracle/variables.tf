variable "tenancy_ocid" {
  description = "Oracle Cloud Tenancy OCID"
  type        = string
}

variable "user_ocid" {
  description = "Oracle Cloud User OCID"
  type        = string
}

variable "fingerprint" {
  description = "API key fingerprint from Oracle Cloud Console"
  type        = string
}

variable "private_key_path" {
  description = "Local path to your OCI API private key (.pem)"
  type        = string
  default     = "~/.oci/oci_api_key.pem"
}

variable "region" {
  description = "Oracle Cloud region identifier (e.g. ap-hyderabad-1, ap-mumbai-1)"
  type        = string
}

variable "compartment_ocid" {
  description = "Compartment OCID (you can use your Tenancy OCID for the root compartment)"
  type        = string
}

variable "ssh_public_key_path" {
  description = "Local path to your SSH public key for logging into the Ubuntu VM"
  type        = string
  default     = "~/.ssh/id_ed25519.pub"
}

variable "instance_shape" {
  description = "Always Free shape: VM.Standard.A1.Flex (ARM, recommended) or VM.Standard.E2.1.Micro (AMD fallback)"
  type        = string
  default     = "VM.Standard.A1.Flex"
}

variable "ocpus" {
  description = "Number of OCPUs (used only when instance_shape is Flex; Always Free allows up to 4)"
  type        = number
  default     = 1
}

variable "memory_in_gbs" {
  description = "RAM in GB (used only when instance_shape is Flex; Always Free allows up to 24)"
  type        = number
  default     = 6
}

variable "availability_domain_index" {
  description = "Availability domain index (0, 1, or 2 — change if the default AD is out of Always Free capacity)"
  type        = number
  default     = 0
}

variable "repo_url" {
  description = "Git repository URL cloned onto the VM during cloud-init"
  type        = string
  default     = "https://github.com/svkarthi/vikram-towers.git"
}
