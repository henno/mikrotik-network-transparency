# 🌐 Mikrotik Network Transparency Tool

A powerful CLI tool for discovering and visualizing network topology from Mikrotik devices and other network equipment. Generates beautiful, interactive HTML network maps showing device connections, ports, and relationships.

![Network Topology Scanner](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

## ✨ Features

- 🔍 **Automatic Network Discovery** - Scans Mikrotik devices via RouterOS API
- 🔗 **LLDP/CDP Support** - Discovers neighbor devices using Link Layer Discovery Protocol
- 📊 **Interactive Visualization** - Generates standalone HTML with beautiful network topology map
- 🎨 **Modern UI** - Clean, responsive design with device information panels
- ⚡ **Fast & Efficient** - Written in Go for maximum performance
- 🔧 **Modular Architecture** - Easy to extend with support for other vendors (Ruckus, Cisco, etc.)
- 📦 **Single Binary** - No dependencies, just download and run
- 🖥️ **Cross-Platform** - Works on macOS, Linux, and Windows

## 🚀 Quick Start

### Installation

#### Option 1: Download Binary (Easiest)
Download the latest binary for your platform from the releases page.

#### Option 2: Build from Source

**Prerequisites:**
- Go 1.21 or later

```bash
# Clone the repository
git clone https://github.com/henno/mikrotik-network-transparency.git
cd mikrotik-network-transparency

# Build the binary
make build

# Or build manually
go build -o netscan ./cmd/netscan
```

### Configuration

1. Copy the example config and edit it:

```bash
cp config/devices.yaml config/devices.yaml
```

2. Edit `config/devices.yaml` with your device information:

```yaml
devices:
  - name: "Main Mikrotik Switch"
    type: mikrotik
    host: 192.168.88.1
    port: 8728
    username: admin
    password: your_password
    enabled: true
```

### Enable Mikrotik RouterOS API

Before using this tool, you need to enable the RouterOS API on your Mikrotik device:

#### Via WinBox/WebFig:
1. Open WinBox or WebFig and connect to your Mikrotik device
2. Go to **IP → Services**
3. Find **api** in the list
4. Double-click to open settings
5. Check **Enabled**
6. Port should be **8728** (default)
7. Click **OK**

#### Via Command Line (SSH/Terminal):
```
/ip service enable api
/ip service set api port=8728
```

#### Security Note:
For better security, you can also enable API-SSL (port 8729):
```
/ip service enable api-ssl
```
Then update your config to use port 8729.

### Usage

Run a network scan:

```bash
# Using the binary directly
./netscan

# Or using make
make scan

# With custom config and output
./netscan -config=config/devices.yaml -output=my-network.html -name="My Network"
```

The tool will:
1. Connect to your Mikrotik device(s)
2. Discover interfaces and neighbor devices
3. Generate an interactive HTML visualization
4. Open the HTML file in your browser

### Command Line Options

```
-config string
      Path to config file (default "config/devices.yaml")
-output string
      Path to output HTML file (default "network-topology.html")
-name string
      Network name for display (default "My Network")
```

## 📖 Usage Examples

### Basic scan:
```bash
./netscan
```

### Custom configuration:
```bash
./netscan -config=/path/to/config.yaml -output=topology.html
```

### Scan with custom network name:
```bash
./netscan -name="Office Network"
```

## 🏗️ Architecture

The project follows a modular architecture:

```
mikrotik-network-transparency/
├── cmd/
│   └── netscan/              # Main CLI application
├── internal/
│   ├── discovery/            # Discovery modules
│   │   ├── discovery.go      # Interface definition
│   │   └── mikrotik/         # Mikrotik implementation
│   ├── topology/             # Topology models
│   └── output/               # HTML generation
├── config/                   # Configuration files
└── Makefile                  # Build automation
```

## 🔧 Adding Support for New Devices

The tool is designed to be modular. To add support for a new device type:

1. Create a new package under `internal/discovery/`
2. Implement the `Discoverer` interface:

```go
type Discoverer interface {
    Discover(ctx context.Context) (*topology.Topology, error)
    Name() string
    Type() string
}
```

3. Register your discoverer in `cmd/netscan/main.go`

Example for SNMP-based devices:

```go
// internal/discovery/snmp/snmp.go
type Discoverer struct {
    config discovery.DeviceConfig
}

func (d *Discoverer) Discover(ctx context.Context) (*topology.Topology, error) {
    // Your SNMP discovery logic here
    // Query LLDP-MIB, CDP-MIB, etc.
    return topology, nil
}
```

## 📊 Output

The tool generates a standalone HTML file with:

- **Interactive Network Graph** - Drag, zoom, and click on devices
- **Device Information** - Click any device to see details
- **Statistics** - Device counts, link counts, etc.
- **Legend** - Color-coded device types
- **Responsive Design** - Works on desktop and mobile

### Screenshot Example

The visualization includes:
- 🔵 Mikrotik devices (blue squares)
- 🟢 Known devices via LLDP (green circles)
- 🟠 Unknown devices (orange circles)
- ➡️ Links with port information

## 🔐 Security Considerations

- **Store credentials securely** - Don't commit passwords to git
- **Use environment variables** or a secrets manager for production
- **Enable API-SSL** for encrypted communication with Mikrotik devices
- **Restrict API access** using Mikrotik firewall rules
- **Use read-only accounts** if possible

## 🧪 Testing

Run tests:
```bash
make test
```

Test with a specific config:
```bash
./netscan -config=test-config.yaml
```

## 🛠️ Development

### Build Commands

```bash
make help          # Show all available commands
make build         # Build for current platform
make build-all     # Build for all platforms
make run           # Build and run
make clean         # Clean build artifacts
make deps          # Download dependencies
make test          # Run tests
make scan          # Quick scan with default config
```

### Project Structure

- `cmd/netscan/` - CLI entry point
- `internal/discovery/` - Discovery implementations
- `internal/topology/` - Data models
- `internal/output/` - HTML generation
- `config/` - Configuration files

## 🐛 Troubleshooting

### "Failed to connect to Mikrotik"
- Verify the RouterOS API is enabled
- Check firewall rules allow access to port 8728/8729
- Verify credentials are correct
- Try pinging the device first

### "No LLDP neighbors found"
- LLDP might not be enabled on connected devices
- Some devices use CDP instead (Cisco)
- Check physical connections

### HTML file doesn't open
- Try opening manually in your browser
- Check file permissions
- Look for JavaScript errors in browser console

## 🗺️ Roadmap

- [ ] SNMP discovery for generic devices
- [ ] CDP (Cisco Discovery Protocol) support
- [ ] Switch port MAC address table analysis
- [ ] Real-time monitoring mode
- [ ] Export to other formats (JSON, Graphviz DOT)
- [ ] Network diagram layouts (hierarchical, circular)
- [ ] Performance metrics collection
- [ ] Multi-router OSPF/BGP topology
- [ ] Docker support

## 📝 License

MIT License - see LICENSE file for details

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📧 Contact

For questions, issues, or suggestions, please open an issue on GitHub.

## 🙏 Acknowledgments

- [RouterOS API Go Library](https://github.com/go-routeros/routeros)
- [Vis.js Network](https://visjs.github.io/vis-network/docs/network/)
- [YAML for Go](https://github.com/go-yaml/yaml)

---

**Built with ❤️ using Go**
