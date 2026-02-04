# Mikrotik Network Transparency Tool - Windows Development Handoff

## Project Overview

You're taking over a Go-based network topology discovery tool that scans Mikrotik devices and generates interactive HTML network maps. The tool is currently working and tested on macOS with a real Mikrotik device.

**Current Status:**
- ✅ Working CLI tool written in Go 1.25+
- ✅ Mikrotik RouterOS API integration (LLDP neighbor discovery)
- ✅ Interactive HTML visualization with Vis.js
- ✅ Modular architecture for adding new device types
- ✅ Successfully tested with real Mikrotik device (discovered device + Ruckus AP via LLDP)
- ✅ Cross-compiled Windows ARM64 binary available

**Project Location:** `/Users/henno/projects/mikrotik-network-transparency/`

## Windows Development Setup Required

You need to set up a Windows development environment from scratch:

1. **Install Go 1.21+** for Windows
2. **Install Git** (if not already installed)
3. **Clone/Copy the project** to your Windows machine
4. **Install dependencies**: `go mod download`
5. **Verify build**: `go build -o netscan.exe ./cmd/netscan`

The project structure:
```
mikrotik-network-transparency/
├── cmd/netscan/main.go           # CLI entry point
├── internal/
│   ├── discovery/
│   │   ├── discovery.go          # Interface definition
│   │   └── mikrotik/mikrotik.go  # Mikrotik discovery implementation
│   ├── topology/models.go        # Device & Link data models
│   └── output/html.go            # HTML generation
├── config/devices.yaml           # Device configuration
└── go.mod
```

## New Feature Required: Network Range Scanning from Windows Routing Table

### Problem Context

The user has a **Windows SSTP VPN connection** that automatically adds routes to the Windows routing table for networks behind the VPN. These networks contain Mikrotik devices that need to be scanned.

### Current Behavior

Right now, the tool only scans devices explicitly listed in `config/devices.yaml`. The user must manually configure each device IP address.

### Required New Feature

**Interactive Network Range Selection:**

1. **Read Windows routing table** to discover network ranges
2. **Present ranges to user** in an interactive CLI prompt
3. **Let user select** which network ranges to scan (multi-select)
4. **Auto-discover Mikrotik devices** in selected ranges
5. **Scan discovered devices** using existing Mikrotik discovery code

### Technical Implementation Guidance

#### Step 1: Read Windows Routing Table

On Windows, you can read the routing table using:
```go
// Execute: route print
// or use: netsh interface ipv4 show route
// Parse output to extract network ranges (destination networks)
```

Example routing table output:
```
Network Destination        Netmask          Gateway       Interface  Metric
10.0.0.0                  255.255.255.0    10.0.0.1      10.0.0.100  25
192.168.88.0              255.255.255.0    192.168.88.1  192.168.88.5  1
```

You need to:
- Parse this output
- Extract network ranges (e.g., `10.0.0.0/24`, `192.168.88.0/24`)
- Filter out default routes, localhost, multicast ranges
- Present only relevant private network ranges (10.x.x.x, 172.16-31.x.x, 192.168.x.x)

#### Step 2: Interactive CLI Selection

Use a library like:
- `github.com/manifoldco/promptui` - interactive CLI prompts
- `github.com/AlecAivazis/survey/v2` - nice CLI surveys

Example:
```go
prompt := promptui.SelectWithAdd{
    Label: "Select network ranges to scan",
    Items: []string{"10.0.0.0/24", "192.168.88.0/24"},
}
```

#### Step 3: Network Scanning

For each selected range:
1. **Ping sweep** to find alive hosts (or try common Mikrotik ports)
2. **Try RouterOS API connection** on port 8728 for each host
3. **If successful**, add to discovered devices
4. **Ask user for credentials** (or use default/common ones)

You can use:
- `github.com/prometheus-community/pro-bing` for ICMP ping
- Or simply try TCP connect to port 8728

#### Step 4: Integration with Existing Code

Modify `cmd/netscan/main.go`:
- Add a `--discover` flag for interactive mode
- If `--discover` is set:
  1. Read routing table
  2. Prompt user for network selection
  3. Scan selected networks
  4. Generate device list
  5. Proceed with normal topology discovery

Keep existing `config/devices.yaml` mode working for non-interactive use.

### Acceptance Criteria

- [ ] Tool reads Windows routing table successfully
- [ ] User can select multiple network ranges from a list
- [ ] Tool scans selected ranges and finds Mikrotik devices
- [ ] User is prompted for credentials if needed
- [ ] Discovered devices are scanned using existing Mikrotik discovery code
- [ ] HTML output is generated with all discovered topology
- [ ] Both interactive (`--discover`) and config file modes work
- [ ] Code is modular and well-documented

### Example User Flow

```
> netscan.exe --discover

🌐 Network Topology Scanner
Reading Windows routing table...

Found network ranges:
✓ 10.0.0.0/24 (VPN)
✓ 192.168.88.0/24 (Local)
  172.16.0.0/16 (VPN)

? Select ranges to scan: (use arrows + space to select)
  [x] 10.0.0.0/24
  [x] 192.168.88.0/24
  [ ] 172.16.0.0/16

Scanning 10.0.0.0/24...
  Found Mikrotik at 10.0.0.1
  Found Mikrotik at 10.0.0.5

Scanning 192.168.88.0/24...
  Found Mikrotik at 192.168.88.1

? Enter default username [admin]:
? Enter default password:

Discovering topology...
[... normal scan output ...]
```

### Files to Modify/Create

1. **Create**: `internal/scanner/network.go` - Network range scanning logic
2. **Create**: `internal/scanner/routing_windows.go` - Windows routing table reader
3. **Modify**: `cmd/netscan/main.go` - Add `--discover` flag and interactive flow
4. **Update**: `go.mod` - Add promptui or survey library

### Testing

Test with your real Windows SSTP VPN setup. The tool should:
1. Detect your VPN routes
2. Let you select them
3. Find the Mikrotik device at 192.168.88.1
4. Generate the same HTML output as before

### Additional Context

- Current config file: `config/devices.yaml` contains one Mikrotik (192.168.88.1)
- Credentials: username `henno`, password `Dt3ftbf`
- The existing discovery code works perfectly - don't break it!
- Focus on Windows-specific routing table reading
- Make it user-friendly and interactive

Good luck! Let me know if you need clarification on any part of the existing codebase.
