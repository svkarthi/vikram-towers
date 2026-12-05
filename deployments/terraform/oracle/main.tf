data "oci_identity_availability_domains" "ads" {
  compartment_id = var.tenancy_ocid
}

data "oci_core_images" "ubuntu" {
  compartment_id           = var.compartment_ocid
  operating_system         = "Canonical Ubuntu"
  operating_system_version = "24.04"
  shape                    = var.instance_shape
  sort_by                  = "TIMECREATED"
  sort_order               = "DESC"
}

locals {
  is_flex_shape       = endswith(var.instance_shape, ".Flex")
  availability_domain = data.oci_identity_availability_domains.ads.availability_domains[var.availability_domain_index].name

  cloud_init = <<-EOF
    #cloud-config
    package_update: true
    packages:
      - ca-certificates
      - curl
      - git
      - iptables-persistent
    runcmd:
      - iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT
      - iptables -I INPUT 6 -m state --state NEW -p tcp --dport 443 -j ACCEPT
      - netfilter-persistent save
      - curl -fsSL https://get.docker.com | sh
      - usermod -aG docker ubuntu
      - su - ubuntu -c "git clone ${var.repo_url} /home/ubuntu/vikram-towers || true"
  EOF
}

resource "oci_core_vcn" "vikram_vcn" {
  compartment_id = var.compartment_ocid
  cidr_blocks    = ["10.0.0.0/16"]
  display_name   = "vikram-towers-vcn"
  dns_label      = "vikramvcn"
}

resource "oci_core_internet_gateway" "vikram_igw" {
  compartment_id = var.compartment_ocid
  vcn_id         = oci_core_vcn.vikram_vcn.id
  display_name   = "vikram-towers-igw"
  enabled        = true
}

resource "oci_core_default_route_table" "vikram_rt" {
  manage_default_resource_id = oci_core_vcn.vikram_vcn.default_route_table_id
  display_name               = "vikram-towers-rt"

  route_rules {
    network_entity_id = oci_core_internet_gateway.vikram_igw.id
    destination       = "0.0.0.0/0"
    destination_type  = "CIDR_BLOCK"
  }
}

resource "oci_core_security_list" "vikram_sl" {
  compartment_id = var.compartment_ocid
  vcn_id         = oci_core_vcn.vikram_vcn.id
  display_name   = "vikram-towers-sl"

  egress_security_rules {
    destination = "0.0.0.0/0"
    protocol    = "all"
  }

  # SSH
  ingress_security_rules {
    protocol = "6"
    source   = "0.0.0.0/0"
    tcp_options {
      min = 22
      max = 22
    }
  }

  # HTTP (for Caddy ACME challenge & redirect to HTTPS)
  ingress_security_rules {
    protocol = "6"
    source   = "0.0.0.0/0"
    tcp_options {
      min = 80
      max = 80
    }
  }

  # HTTPS
  ingress_security_rules {
    protocol = "6"
    source   = "0.0.0.0/0"
    tcp_options {
      min = 443
      max = 443
    }
  }
  # PostgreSQL (5432) is intentionally NOT exposed.
}

resource "oci_core_subnet" "vikram_subnet" {
  compartment_id             = var.compartment_ocid
  vcn_id                     = oci_core_vcn.vikram_vcn.id
  cidr_block                 = "10.0.1.0/24"
  display_name               = "vikram-towers-public-subnet"
  dns_label                  = "vikramsub"
  security_list_ids          = [oci_core_security_list.vikram_sl.id]
  prohibit_public_ip_on_vnic = false
}

resource "oci_core_instance" "vikram_api" {
  availability_domain = local.availability_domain
  compartment_id      = var.compartment_ocid
  display_name        = "vikram-towers-api"
  shape               = var.instance_shape

  dynamic "shape_config" {
    for_each = local.is_flex_shape ? [1] : []
    content {
      ocpus         = var.ocpus
      memory_in_gbs = var.memory_in_gbs
    }
  }

  create_vnic_details {
    subnet_id        = oci_core_subnet.vikram_subnet.id
    assign_public_ip = true
    display_name     = "vikram-towers-vnic"
  }

  source_details {
    source_type             = "image"
    source_id               = data.oci_core_images.ubuntu.images[0].id
    boot_volume_size_in_gbs = 50
  }

  metadata = {
    ssh_authorized_keys = trimspace(file(pathexpand(var.ssh_public_key_path)))
    user_data           = base64encode(local.cloud_init)
  }
}
