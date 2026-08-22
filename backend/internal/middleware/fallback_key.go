package middleware

import "net"

func fallbackClientKey(prefix, address string) string {
	host, _, err := net.SplitHostPort(address)
	if err == nil {
		return "fallback:" + prefix + ":" + host
	}
	return "fallback:" + prefix + ":" + address
}
