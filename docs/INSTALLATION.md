# Installation Guide

## 1. Supported Platform

The installer supports **Ubuntu 24.04 LTS**. Run it as `root` or through `sudo`.

Recommended baseline:

- 1 vCPU or more
- 1 GB RAM or more
- Public IPv4 recommended
- Optional public IPv6
- A DNS name if HTTPS will be enabled
- TCP/80 and TCP/443 reachable when using Let's Encrypt

Use a clean VM for a first deployment. For an existing installation, follow the [upgrade guide](UPGRADE.md). The source build uses Go 1.26.11. The installer can download that Go toolchain using the Go module proxy and checksum database.

## 2. Prepare DNS

Create an A record pointing the RouteGlass hostname to the VM public IPv4. Add an AAAA record only if IPv6 is configured and reachable.

Example:

```text
lg.example.net -> 203.0.113.10
```

Verify before requesting Let's Encrypt:

```bash
getent ahosts lg.example.net
curl -I http://lg.example.net
```

## 3. Install

Download and install the release:

```bash
sudo apt update && sudo apt upgrade -y
sudo apt install -y wget unzip
release=https://github.com/herzadigital/RouteGlass/releases/download/v1.4.5
wget "$release/routeglass-1.4.5.zip" "$release/SHA256SUMS"
sha256sum -c SHA256SUMS --ignore-missing
unzip routeglass-1.4.5.zip
cd routeglass-1.4.5
sudo ./installer/install.sh
```

The installer stops on errors. A successful installation ends with:

```text
RouteGlass installation completed successfully
```

## 4. Installer Questions

### Basic identity

- **Company Name**: displayed in the RouteGlass interface.
- **ASN**: numbers only.
- **POP / Location Name**: descriptive POP location.
- **Test IPv4 / IPv6**: optional addresses displayed to visitors.
- **Domain Name**: the public hostname served by Nginx.

### Rate limiting

Enable rate limiting on public installations to provide lightweight protection against repeated or automated requests from the same source IP.

When enabled, RouteGlass uses two independent Nginx rate-limit zones:

- `routeglass_web`: 5 requests/second with burst 30 for normal web traffic.
- `routeglass_diag`: 30 requests/minute with burst 10 for `/api/diagnostics` and `/api/bgp`.

Requests exceeding the configured limit return HTTP `429 Too Many Requests`.

The two zones are intentionally independent so repeated diagnostic or BGP operations do not consume the request budget used by ordinary web-interface traffic.

### Test Files

Enable with `y`, then enter sizes as numbers separated by spaces:

```text
100 500 1000
```

This creates sparse files named `100MB.bin`, `500MB.bin`, and `1000MB.bin` under `/testfiles/`.

### BGP Lookup

The installer asks:

```text
Enable BGP Lookup? [y/N]:
```

If enabled, select exactly one BGP router backend:

1. MikroTik RouterOS v7
2. Juniper Junos
3. VyOS / FRRouting

#### MikroTik

Provide:

- API-SSL address and port
- Read-only username
- Password
- Exported CA certificate path

The certificate is copied to `/etc/routeglass/certs/mikrotik-ca.crt` and the password is stored with mode `0600`.

#### Juniper

Provide:

- Router IP address or hostname
- SSH port, default `22`
- Read-only username
- Path to the private SSH key
- Path to a verified OpenSSH `known_hosts` file

Example:

```text
Juniper SSH address (IP or hostname): 192.0.2.1
Juniper SSH port [22]:
Juniper read-only username: routeglass
Path to Juniper private SSH key: /root/juniper_routeglass
Path to trusted Juniper known_hosts file: /root/juniper_known_hosts
Junos logical system (optional):
```

The private key is copied into `/etc/routeglass/ssh/juniper_routeglass` with restrictive permissions. The installer copies the supplied host-key file to `/etc/routeglass/ssh/juniper_known_hosts`. See [Juniper setup](JUNIPER.md) for host-key verification and the optional logical system.

#### VyOS

Provide:

- VyOS router IP address or hostname
- SSH port, default 22
- Dedicated read-only username
- Path to the private SSH key
- Path to a verified OpenSSH `known_hosts` file

Example:

```text
VyOS SSH address (IP or hostname): 192.0.2.1
VyOS SSH port [22]:
VyOS read-only username: routeglass
Path to VyOS private SSH key: /root/vyos_routeglass
Path to trusted VyOS known_hosts file: /root/vyos_known_hosts
```

The private key is copied into /etc/routeglass/ssh/vyos_routeglass with restrictive permissions. The installer copies the verified VyOS host-key file to `/etc/routeglass/ssh/vyos_known_hosts`. Verify its fingerprint through the router console before installation.

RouteGlass uses SSH to execute read-only FRRouting vtysh commands and requests JSON output for route and BGP lookups. 

For IPv4, RouteGlass uses:

```text
vtysh -c "show ip route TARGET json"
vtysh -c "show bgp ipv4 unicast PREFIX json"
```

For IPv6, RouteGlass uses:

```text
vtysh -c "show ipv6 route TARGET json"
vtysh -c "show bgp ipv6 unicast PREFIX json"
```

Only one BGP backend can be configured per RouteGlass installation.

### Let's Encrypt and HTTPS

Choose `y` only after DNS is pointing to the VM and TCP/80 is reachable from the Internet.

When HTTPS provisioning succeeds, the installer enables HSTS with `max-age=31536000`. The policy intentionally does not use `includeSubDomains`.

HSTS is added only after Certbot successfully provisions HTTPS. If HTTPS is skipped during installation and enabled manually later, review the Nginx security-header configuration and enable HSTS after HTTPS has been verified.

The installer hardens Nginx to permit TLS 1.2 and TLS 1.3 while disabling TLS 1.0 and TLS 1.1.

RouteGlass itself remains bound to `127.0.0.1:8080`. Public HTTP and HTTPS traffic should be served through Nginx rather than exposing the Go backend directly.

## 5. Post-install Verification

```bash
systemctl status routeglass
systemctl status nginx
curl -sS http://127.0.0.1:8080/
```

For the public site:

```bash
curl -I http://your-domain.example
curl -I https://your-domain.example
```

## 6. Service Management

```bash
sudo systemctl restart routeglass
sudo systemctl restart nginx
sudo journalctl -u routeglass -f
```

## 7. Upgrades

Follow the [upgrade guide](UPGRADE.md) to preserve backend credentials, test files, and Nginx configuration.

## VyOS

Choose backend `3) VyOS` when BGP lookup is enabled. Provide the VyOS SSH address, optional port (default 22), dedicated read-only username, and private SSH key. See `VYOS.md` for the commands and security model.
