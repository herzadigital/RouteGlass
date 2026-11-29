# Juniper Junos BGP Backend

## Security Model

RouteGlass connects to Junos using a dedicated read-only account and SSH public-key authentication. The installer takes a verified router host key in OpenSSH `known_hosts` format. RouteGlass uses strict host-key checking with that file.

Do not reuse a super-user account.

## Recommended Connectivity

The preferred design is to restrict SSH access with routing and firewall policy so that only the RouteGlass VM can reach the router management or lookup endpoint. A private transport path is preferred when available, but the installer also supports a public address when access is tightly restricted.

## Router User

Create a dedicated user with permissions sufficient only for route inspection. Validate manually before installing RouteGlass:

```text
show route 1.1.1.1
```

The account must not be able to enter configuration mode.

## SSH Key

Generate a dedicated key pair on the RouteGlass VM:

```bash
ssh-keygen -t ed25519 -f /etc/routeglass/juniper_routeglass -C routeglass
```

Install the public key for the dedicated Junos user. Protect the private key:

```bash
chmod 600 /etc/routeglass/juniper_routeglass
```

Give the installer the path to the private key. Install the corresponding `.pub` key on Junos.

## Port

The default prompt is:

```text
Juniper SSH port [22]:
```

Enter a different port only if your Junos SSH service uses a non-standard port.

## Verify the SSH host key

Obtain the host-key fingerprint from the router console or a trusted administrator. If you gather the public host key from the network, compare its fingerprint with that independent record before supplying the file to the installer:

```bash
ssh-keyscan -p 22 ROUTER_HOST > juniper_known_hosts
ssh-keygen -lf juniper_known_hosts
```

Keep only the independently verified key entries. The file must identify the same address and port used by RouteGlass. OpenSSH uses `[host]:port` for non-default ports.

## Routing context

Leave the installer’s logical system prompt blank to use the routing context of the SSH account. To use one designated context, enter its exact Junos name. For an existing instance, set `juniper.logical_system` in `/etc/routeglass/config.json` and restart RouteGlass. The name is instance-wide. Operators can use separate RouteGlass instances when visitors need to query different contexts.

The read-only user must be allowed to inspect routes in the configured context. Confirm both address families as the RouteGlass service user, using the same private key and host-key file as the application:

```bash
sudo -u routeglass ssh -F /dev/null -i /etc/routeglass/ssh/juniper_routeglass \
  -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes \
  -o GlobalKnownHostsFile=/dev/null \
  -o UserKnownHostsFile=/etc/routeglass/ssh/juniper_known_hosts \
  USER@ROUTER_HOST 'show route 1.1.1.1 logical-system CONTEXT extensive | display xml | no-more'
```

Omit `logical-system CONTEXT` for the account’s default context, or use an IPv6 address to check the IPv6 table. A successful query can have no matching route. Verify a representative advertised prefix when checking context reachability.

## Web and API checks

Run BGP lookups through the Web UI and check the prefix, next hop, protocol and AS path. The combined API and the legacy BGP endpoint return the same result structure.

```bash
curl -fsS 'http://127.0.0.1:8080/api/diagnostics?type=bgp&target=1.1.1.1'
curl -fsS 'http://127.0.0.1:8080/api/bgp?target=2606:4700:4700::1111'
```

The parser uses structured Junos XML. It reads attributes from the selected route entry. For SSH and Junos RPC failures, the public API returns HTTP 503 and details are recorded in the service journal.
