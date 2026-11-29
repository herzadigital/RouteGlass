# Upgrade an existing RouteGlass installation

This procedure applies to the upstream Ubuntu systemd installation. For a customized service, check the existing unit and adapt paths before proceeding. Schedule a short interruption for restarting RouteGlass.

1. Download the v1.4.5 source archive and checksum from [GitHub Releases](https://github.com/herzadigital/RouteGlass/releases). Run the checksum verification in the [installation guide](INSTALLATION.md), then extract the source into a separate directory.
2. Back up the existing service binary, `/etc/routeglass`, and any custom service and Nginx configuration. Store the backups in a root-only directory because the configuration can contain credentials. Review the current binary and service account before replacing anything.
3. Build and test from the extracted source:

   ```bash
   GOTOOLCHAIN=go1.26.11 go test ./...
   GOTOOLCHAIN=go1.26.11 go build -o routeglass-server ./cmd/routeglass-server
   ```

4. For Junos or VyOS, check that the configured `known_hosts_file` is readable by the service account and contains the verified key of the exact router address and port. Validate a read-only SSH query using the pinned key. Junos can keep the existing routing context or use the optional `juniper.logical_system` setting. See [Junos setup](JUNIPER.md).
5. Place the new binary beside the current binary and move it into place on the same filesystem. The stock unit runs as `routeglass`.

   ```bash
   sudo install -o root -g routeglass -m 0755 routeglass-server /opt/routeglass/bin/routeglass-server.new
   sudo mv -f /opt/routeglass/bin/routeglass-server.new /opt/routeglass/bin/routeglass-server
   sudo systemctl restart routeglass
   sudo systemctl is-active routeglass
   ```

6. Check the public site in a browser and run IPv4 and IPv6 BGP lookups for representative targets if BGP is enabled. Verify ping, traceroute and MTR, along with any configured test files. If a check fails, inspect `journalctl -u routeglass` and roll back as needed.

## Rollback

Install the backed-up binary to `/opt/routeglass/bin/routeglass-server.new` with the original owner and mode, move it over the installed binary, and restore the settings changed during the upgrade. Restart RouteGlass and repeat the health and backend checks.
