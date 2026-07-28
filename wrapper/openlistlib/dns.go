package openlistlib

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

const hostnameResolutionTimeout = 5 * time.Second

// VerifyHostnameResolution exercises the resolver used by OpenList's Go HTTP
// clients. It does not substitute a DNS server or retry through another path.
func VerifyHostnameResolution(hostname string) error {
	hostname = strings.TrimSpace(hostname)
	if hostname == "" {
		return fmt.Errorf("hostname resolution requires a non-empty hostname")
	}

	ctx, cancel := context.WithTimeout(context.Background(), hostnameResolutionTimeout)
	defer cancel()

	addresses, err := net.DefaultResolver.LookupHost(ctx, hostname)
	if err != nil {
		return fmt.Errorf("resolve hostname %q: %w", hostname, err)
	}
	if len(addresses) == 0 {
		return fmt.Errorf("resolve hostname %q: resolver returned no addresses", hostname)
	}
	return nil
}
