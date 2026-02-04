package mikrotik

import (
	"context"
	"fmt"
	"strings"

	"github.com/henno/mikrotik-network-transparency/internal/discovery"
	"github.com/henno/mikrotik-network-transparency/internal/topology"
	"gopkg.in/routeros.v2"
)

// Discoverer implements the discovery.Discoverer interface for Mikrotik devices
type Discoverer struct {
	config discovery.DeviceConfig
}

// New creates a new Mikrotik discoverer
func New(config discovery.DeviceConfig) *Discoverer {
	return &Discoverer{
		config: config,
	}
}

// Name returns the name of this discoverer
func (d *Discoverer) Name() string {
	return d.config.Name
}

// Type returns the type of devices this discoverer handles
func (d *Discoverer) Type() string {
	return "mikrotik"
}

// Discover performs device discovery on a Mikrotik device
func (d *Discoverer) Discover(ctx context.Context) (*topology.Topology, error) {
	topo := topology.NewTopology()

	fmt.Printf("🔍 Connecting to Mikrotik %s (%s:%d)...\n", d.config.Name, d.config.Host, d.config.Port)

	// Connect to Mikrotik RouterOS API
	client, err := routeros.Dial(fmt.Sprintf("%s:%d", d.config.Host, d.config.Port), d.config.Username, d.config.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Mikrotik: %w", err)
	}
	defer client.Close()

	fmt.Printf("✅ Connected to Mikrotik %s\n", d.config.Name)

	// Get system identity and info
	identity, model, err := d.getSystemInfo(client)
	if err != nil {
		return nil, fmt.Errorf("failed to get system info: %w", err)
	}

	fmt.Printf("📊 Device: %s (Model: %s)\n", identity, model)

	// Create main device
	mainDevice := topology.Device{
		ID:      fmt.Sprintf("mikrotik-%s", d.config.Host),
		Name:    identity,
		Type:    "mikrotik",
		IPAddr:  d.config.Host,
		Model:   model,
		Vendor:  "Mikrotik",
		Metadata: map[string]string{
			"source": "mikrotik-api",
		},
	}
	topo.AddDevice(mainDevice)

	// Get interfaces
	interfaces, err := d.getInterfaces(client)
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	fmt.Printf("📡 Found %d interfaces\n", len(interfaces))

	// Get LLDP neighbors
	neighbors, err := d.getLLDPNeighbors(client)
	if err != nil {
		fmt.Printf("⚠️  Warning: Could not get LLDP neighbors: %v\n", err)
		// Don't fail, just continue without neighbor info
	} else {
		fmt.Printf("🔗 Found %d LLDP neighbors\n", len(neighbors))

		// Process neighbors and create devices/links
		for _, neighbor := range neighbors {
			// Create neighbor device
			neighborDevice := topology.Device{
				ID:      fmt.Sprintf("device-%s", sanitizeID(neighbor.ChassisID)),
				Name:    neighbor.SystemName,
				Type:    "unknown",
				MACAddr: neighbor.ChassisID,
				Vendor:  neighbor.SystemDescription,
				Metadata: map[string]string{
					"source": "lldp",
				},
			}
			topo.AddDevice(neighborDevice)

			// Create link
			link := topology.Link{
				ID:         fmt.Sprintf("link-%s-%s", mainDevice.ID, neighborDevice.ID),
				SourceID:   mainDevice.ID,
				TargetID:   neighborDevice.ID,
				SourcePort: neighbor.LocalInterface,
				TargetPort: neighbor.PortID,
				Protocol:   "LLDP",
				Label:      fmt.Sprintf("%s → %s", neighbor.LocalInterface, neighbor.PortID),
			}
			topo.AddLink(link)
		}
	}

	return topo, nil
}

// getSystemInfo retrieves system identity and model
func (d *Discoverer) getSystemInfo(client *routeros.Client) (string, string, error) {
	// Get system identity
	reply, err := client.Run("/system/identity/print")
	if err != nil {
		return "", "", err
	}

	identity := "Unknown"
	if len(reply.Re) > 0 {
		if name, ok := reply.Re[0].Map["name"]; ok {
			identity = name
		}
	}

	// Get system resource (for model info)
	reply, err = client.Run("/system/resource/print")
	if err != nil {
		return identity, "", err
	}

	model := "Unknown"
	if len(reply.Re) > 0 {
		if boardName, ok := reply.Re[0].Map["board-name"]; ok {
			model = boardName
		}
	}

	return identity, model, nil
}

// Interface represents a network interface
type Interface struct {
	Name       string
	Type       string
	MACAddress string
	Running    bool
}

// getInterfaces retrieves all interfaces
func (d *Discoverer) getInterfaces(client *routeros.Client) ([]Interface, error) {
	reply, err := client.Run("/interface/print")
	if err != nil {
		return nil, err
	}

	interfaces := make([]Interface, 0, len(reply.Re))
	for _, re := range reply.Re {
		iface := Interface{
			Name: re.Map["name"],
			Type: re.Map["type"],
		}
		if mac, ok := re.Map["mac-address"]; ok {
			iface.MACAddress = mac
		}
		if running, ok := re.Map["running"]; ok {
			iface.Running = running == "true"
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

// LLDPNeighbor represents an LLDP neighbor
type LLDPNeighbor struct {
	LocalInterface    string
	ChassisID         string
	PortID            string
	SystemName        string
	SystemDescription string
}

// getLLDPNeighbors retrieves LLDP neighbors
func (d *Discoverer) getLLDPNeighbors(client *routeros.Client) ([]LLDPNeighbor, error) {
	reply, err := client.Run("/ip/neighbor/print")
	if err != nil {
		return nil, err
	}

	neighbors := make([]LLDPNeighbor, 0, len(reply.Re))
	for _, re := range reply.Re {
		neighbor := LLDPNeighbor{
			LocalInterface: re.Map["interface"],
		}

		// Get various fields
		if chassisID, ok := re.Map["mac-address"]; ok {
			neighbor.ChassisID = chassisID
		}
		if identity, ok := re.Map["identity"]; ok {
			neighbor.SystemName = identity
		}
		if platform, ok := re.Map["platform"]; ok {
			neighbor.SystemDescription = platform
		}
		if address, ok := re.Map["address"]; ok {
			neighbor.PortID = address
		}

		// Only add if we have at least chassis ID
		if neighbor.ChassisID != "" {
			neighbors = append(neighbors, neighbor)
		}
	}

	return neighbors, nil
}

// sanitizeID creates a valid ID from a string
func sanitizeID(s string) string {
	// Replace invalid characters
	s = strings.ReplaceAll(s, ":", "-")
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ToLower(s)
	return s
}
