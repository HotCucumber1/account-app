package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	for _, name := range []string{"account-service", "account-service.", "account-service.ispring.lan",
		"grpclb._dns_config.account-service", "grpclb._dns_config.account-service.ispring.lan"} {
		start := time.Now()
		addrs, err := net.LookupHost(name)
		fmt.Printf("LookupHost(%q): %v err=%v addrs=%v\n", name, time.Since(start), err, addrs)
	}
	start := time.Now()
	txt, err := net.LookupTXT("grpclb._dns_config.account-service")
	fmt.Printf("LookupTXT(grpclb._dns_config.account-service): %v err=%v txt=%v\n", time.Since(start), err, txt)
}
