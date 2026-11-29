package juniper

import (
	"context"
	"net/netip"
	"strings"
	"testing"

	"github.com/herzadigital/routeglass/internal/config"
)

func TestXMLActiveRoute(t *testing.T) {
	s := `<rpc-reply><route-information><route-table><rt><rt-destination>192.0.2.0</rt-destination><rt-prefix-length>24</rt-prefix-length><tsi>Localpref: 105 AS path: 64512 I</tsi><rt-entry><protocol-name>BGP</protocol-name><local-preference>10</local-preference></rt-entry><rt-entry><current-active/><protocol-name>BGP</protocol-name><preference>170</preference><local-preference>220</local-preference><as-path>AS path: 64496 I</as-path><nh><to>192.0.2.2</to></nh><nh><to>192.0.2.3</to><selected-next-hop/></nh><communities><community>64496:1</community></communities></rt-entry></rt></route-table></route-information></rpc-reply>`
	r, e := parseXML([]byte(s), netip.MustParseAddr("192.0.2.1"))
	if e != nil || r.Prefix != "192.0.2.0/24" || r.Protocol != "BGP" || r.ASPath != "64496 I" || r.Raw["local_preference"] != "220" || r.Gateway != "192.0.2.3" || r.Raw["communities"] != "64496:1" || r.Raw["active"] != "true" {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestXMLStaticIPv6(t *testing.T) {
	s := `<rpc-reply><route-information><route-table><rt><rt-destination>2001:db8::</rt-destination><rt-prefix-length>32</rt-prefix-length><rt-entry><active-tag>*</active-tag><protocol-name>Static</protocol-name></rt-entry></rt></route-table></route-information></rpc-reply>`
	r, e := parseXML([]byte(s), netip.MustParseAddr("2001:db8::1"))
	if e != nil || r.Prefix != "2001:db8::/32" || r.Protocol != "Static" {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestXMLNoRoute(t *testing.T) {
	r, e := parseXML([]byte("<rpc-reply><route-information/></rpc-reply>"), netip.MustParseAddr("192.0.2.1"))
	if e != nil || r.Prefix != "" {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestXMLRejectErrors(t *testing.T) {
	for _, s := range []string{"", "error: permission denied", "<rpc-reply><rpc-error/></rpc-reply>", "<rpc-reply><route-information><error/></route-information></rpc-reply>", "<rpc-reply>"} {
		if _, e := parseXML([]byte(strings.TrimSpace(s)), netip.MustParseAddr("192.0.2.1")); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestLogicalSystemRouteCommand(t *testing.T) {
	ip := netip.MustParseAddr("192.0.2.1")
	for _, name := range []string{"", "DOMESTIK", "TELKOM", "INTERNATIONAL"} {
		command, err := routeCommand(ip, name)
		want := "show route 192.0.2.1"
		if name != "" {
			want += " logical-system " + name
		}
		want += " extensive | display xml | no-more"
		if err != nil || command != want {
			t.Errorf("logical system %q: got %q, %v, want %q", name, command, err, want)
		}
	}
	for _, name := range []string{"all", "-invalid", "two words"} {
		if _, err := routeCommand(ip, name); err == nil {
			t.Errorf("accepted invalid logical system %q", name)
		}
	}
}

func TestRejectScopedIPv6(t *testing.T) {
	client := New(config.JuniperConfig{})
	_, err := client.Lookup(context.Background(), "fe80::1%eth0")
	if err == nil || !strings.Contains(err.Error(), "without a zone") {
		t.Fatalf("scoped IPv6 validation returned %v", err)
	}
}
