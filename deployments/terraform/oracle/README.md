# Terraform — Oracle Cloud Always Free VM for Vikram Towers

Provisions the complete Oracle Cloud Always Free network + Ubuntu 24.04 VM with Docker, firewall ports `22`/`80`/`443` (port `5432` closed), and clones the repo automatically via cloud-init.

## 1. Prerequisites on Your Mac

```bash
brew install terraform
```

Ensure you have an SSH key (`~/.ssh/id_ed25519.pub`). If not:

```bash
ssh-keygen -t ed25519
```

## 2. Create an OCI API Key (One-Time)

1. In Oracle Cloud Console, click your **Profile icon (top right) -> User Settings -> API Keys -> Add API Key**.
2. Select **Generate API Key Pair**, download the **Private Key** to `~/.oci/oci_api_key.pem`, and run `chmod 600 ~/.oci/oci_api_key.pem`.
3. Click **Add** and copy the shown `user`, `fingerprint`, `tenancy`, and `region` values.

## 3. Configure and Apply Locally

```bash
cd deployments/terraform/oracle
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your OCI values

terraform init
terraform plan
terraform apply
```

> **Tip:** If Oracle reports *"Out of host capacity"* for `VM.Standard.A1.Flex`, either change `availability_domain_index` to `1` or `2`, or set `instance_shape = "VM.Standard.E2.1.Micro"` in `terraform.tfvars` and re-run `terraform apply`.

## 4. Start the Backend on the New VM

Wait ~2 minutes after `terraform apply` for cloud-init to finish installing Docker, then SSH in using the `ssh_command` output:

```bash
ssh ubuntu@<public_ip>
cd /home/ubuntu/vikram-towers
```

Create `.env` and start `docker-compose.oracle.yml` as documented in [docs/deployment-guide.md](../../../docs/deployment-guide.md).
