package mikrotik

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/herzadigital/routeglass/internal/config"
)

func TestLookupIPv4AndIPv6(t *testing.T) {
	https := httptest.NewTLSServer(http.NotFoundHandler())
	cert := https.TLS.Certificates[0]
	https.Close()
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	router := tls.NewListener(socket, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	defer router.Close()
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	key := filepath.Join(dir, "password")
	if err = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(key, []byte("test-password"), 0600); err != nil {
		t.Fatal(err)
	}
	probe := func(conn net.Conn) error {
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		in := bufio.NewReader(conn)
		login, err := readSentence(in)
		if err != nil || len(login) != 3 || login[0] != "/login" {
			return fmt.Errorf("expected login, got %v: %v", login, err)
		}
		if err = writeSentence(conn, "!done"); err != nil {
			return err
		}
		query, err := readSentence(in)
		if err != nil || len(query) != 1 || query[0] != "/routing/route/print" {
			return fmt.Errorf("expected route query, got %v: %v", query, err)
		}
		for _, prefix := range []string{"0.0.0.0/0", "192.0.2.0/24", "::/0", "2001:db8::/32"} {
			if err = writeSentence(conn, "!re", "=dst-address="+prefix, "=protocol=bgp", "=bgp.as-path=64500"); err != nil {
				return err
			}
		}
		return writeSentence(conn, "!done")
	}
	client := New(config.MikroTikConfig{Address: router.Addr().String(), Username: "test", PasswordFile: key, CAFile: ca})
	for target, prefix := range map[string]string{"192.0.2.1": "192.0.2.0/24", "2001:db8::1": "2001:db8::/32"} {
		done := make(chan error, 1)
		go func() {
			conn, err := router.Accept()
			if err == nil {
				err = probe(conn)
			}
			done <- err
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		result, err := client.Lookup(ctx, target)
		cancel()
		if err != nil || result.Prefix != prefix || result.Protocol != "bgp" || result.ASPath != "64500" {
			t.Fatalf("%s: result %+v, error %v", target, result, err)
		}
		if err = <-done; err != nil {
			t.Fatal(err)
		}
	}
}
