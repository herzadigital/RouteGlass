package vyos

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/herzadigital/routeglass/internal/config"
)

func TestLookupIPv4AndIPv6(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	ssh := `#!/bin/sh
for arg do command=$arg; done
case "$command" in
 'vtysh -c "show ip route 192.0.2.1 json"')
  printf '%s' '{"192.0.2.0/24":[{"protocol":"bgp","distance":20}]}';;
 'vtysh -c "show ipv6 route 2001:db8::1 json"')
  printf '%s' '{"2001:db8::/32":[{"protocol":"bgp","distance":20}]}';;
 'vtysh -c "show bgp ipv4 unicast 192.0.2.0/24 json"'|'vtysh -c "show bgp ipv6 unicast 2001:db8::/32 json"')
  printf '%s' '{"paths":[{"aspath":{"string":"64500"},"bestpath":{"overall":true},"nexthops":[{"ip":"2001:db8::2"}]}]}';;
 *) exit 1;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(ssh), 0700); err != nil {
		t.Fatal(err)
	}
	client := New(config.VyOSConfig{
		Address: "2001:db8::10", Port: 22, Username: "routeglass",
		PrivateKeyFile: "test-key", KnownHostsFile: "test-known-hosts",
	})
	for target, prefix := range map[string]string{"192.0.2.1": "192.0.2.0/24", "2001:db8::1": "2001:db8::/32"} {
		result, err := client.Lookup(context.Background(), target)
		if err != nil || result.Prefix != prefix || result.Protocol != "bgp" || result.Distance != "20" || result.ASPath != "64500" || result.Gateway != "2001:db8::2" {
			t.Errorf("%s: result %+v, error %v", target, result, err)
		}
	}
	if _, err := client.Lookup(context.Background(), "fe80::1%eth0"); err == nil || !strings.Contains(err.Error(), "without a zone") {
		t.Fatalf("scoped IPv6 validation returned %v", err)
	}
}
