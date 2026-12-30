package configs

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
)

func LoadTrustedProxies() ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for _, value := range strings.Split(os.Getenv("FENLOW_TRUSTED_PROXY_CIDRS"), ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy CIDR")
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}
