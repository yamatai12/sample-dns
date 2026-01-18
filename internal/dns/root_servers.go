package dns

import "math/rand"

// RootServer represents a DNS root server
type RootServer struct {
	Name string
	IPv4 string
	IPv6 string
}

// RootServers contains the 13 DNS root servers (a-m.root-servers.net)
var RootServers = []RootServer{
	{
		Name: "a.root-servers.net.",
		IPv4: "198.41.0.4",
		IPv6: "2001:503:ba3e::2:30",
	},
	{
		Name: "b.root-servers.net.",
		IPv4: "199.9.14.201",
		IPv6: "2001:500:200::b",
	},
	{
		Name: "c.root-servers.net.",
		IPv4: "192.33.4.12",
		IPv6: "2001:500:2::c",
	},
	{
		Name: "d.root-servers.net.",
		IPv4: "199.7.91.13",
		IPv6: "2001:500:2d::d",
	},
	{
		Name: "e.root-servers.net.",
		IPv4: "192.203.230.10",
		IPv6: "2001:500:a8::e",
	},
	{
		Name: "f.root-servers.net.",
		IPv4: "192.5.5.241",
		IPv6: "2001:500:2f::f",
	},
	{
		Name: "g.root-servers.net.",
		IPv4: "192.112.36.4",
		IPv6: "2001:500:12::d0d",
	},
	{
		Name: "h.root-servers.net.",
		IPv4: "198.97.190.53",
		IPv6: "2001:500:1::53",
	},
	{
		Name: "i.root-servers.net.",
		IPv4: "192.36.148.17",
		IPv6: "2001:7fe::53",
	},
	{
		Name: "j.root-servers.net.",
		IPv4: "192.58.128.30",
		IPv6: "2001:503:c27::2:30",
	},
	{
		Name: "k.root-servers.net.",
		IPv4: "193.0.14.129",
		IPv6: "2001:7fd::1",
	},
	{
		Name: "l.root-servers.net.",
		IPv4: "199.7.83.42",
		IPv6: "2001:500:9f::42",
	},
	{
		Name: "m.root-servers.net.",
		IPv4: "202.12.27.33",
		IPv6: "2001:dc3::35",
	},
}

// GetRandomRootServer returns a random root server IPv4 address
func GetRandomRootServer() string {
	server := RootServers[rand.Intn(len(RootServers))]
	return server.IPv4
}

// GetAllRootServerIPs returns all root server IPv4 addresses
func GetAllRootServerIPs() []string {
	ips := make([]string, len(RootServers))
	for i, server := range RootServers {
		ips[i] = server.IPv4
	}
	return ips
}
