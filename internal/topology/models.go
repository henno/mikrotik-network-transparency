package topology

// Device represents a network device
type Device struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Type     string            `json:"type"` // mikrotik, ruckus, generic, etc.
	IPAddr   string            `json:"ip_address"`
	MACAddr  string            `json:"mac_address,omitempty"`
	Model    string            `json:"model,omitempty"`
	Vendor   string            `json:"vendor,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Link represents a connection between two devices
type Link struct {
	ID           string `json:"id"`
	SourceID     string `json:"source"`
	TargetID     string `json:"target"`
	SourcePort   string `json:"source_port,omitempty"`
	TargetPort   string `json:"target_port,omitempty"`
	Protocol     string `json:"protocol,omitempty"` // LLDP, CDP, etc.
	Speed        string `json:"speed,omitempty"`
	Label        string `json:"label,omitempty"` // Display label for the link
}

// Topology represents the complete network topology
type Topology struct {
	Devices []Device `json:"devices"`
	Links   []Link   `json:"links"`
}

// NewTopology creates a new empty topology
func NewTopology() *Topology {
	return &Topology{
		Devices: make([]Device, 0),
		Links:   make([]Link, 0),
	}
}

// AddDevice adds a device to the topology if it doesn't exist
func (t *Topology) AddDevice(device Device) {
	// Check if device already exists
	for i, d := range t.Devices {
		if d.ID == device.ID {
			// Update existing device
			t.Devices[i] = device
			return
		}
	}
	// Add new device
	t.Devices = append(t.Devices, device)
}

// AddLink adds a link to the topology if it doesn't exist
func (t *Topology) AddLink(link Link) {
	// Check if link already exists
	for i, l := range t.Links {
		if l.ID == link.ID {
			// Update existing link
			t.Links[i] = link
			return
		}
	}
	// Add new link
	t.Links = append(t.Links, link)
}

// GetDevice returns a device by ID
func (t *Topology) GetDevice(id string) *Device {
	for _, d := range t.Devices {
		if d.ID == id {
			return &d
		}
	}
	return nil
}
