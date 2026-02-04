package discovery

import (
	"context"

	"github.com/henno/mikrotik-network-transparency/internal/topology"
)

// Discoverer is the interface that all device discoverers must implement
type Discoverer interface {
	// Discover performs device discovery and returns discovered devices and links
	Discover(ctx context.Context) (*topology.Topology, error)

	// Name returns the name of this discoverer
	Name() string

	// Type returns the type of devices this discoverer handles
	Type() string
}

// DeviceConfig represents the configuration for a device
type DeviceConfig struct {
	Name          string            `yaml:"name"`
	Type          string            `yaml:"type"`
	Host          string            `yaml:"host"`
	Port          int               `yaml:"port"`
	Username      string            `yaml:"username"`
	Password      string            `yaml:"password"`
	SNMPCommunity string            `yaml:"snmp_community"`
	SNMPVersion   string            `yaml:"snmp_version"`
	Enabled       bool              `yaml:"enabled"`
	Metadata      map[string]string `yaml:"metadata"`
}

// Config represents the overall configuration
type Config struct {
	Devices []DeviceConfig `yaml:"devices"`
}
