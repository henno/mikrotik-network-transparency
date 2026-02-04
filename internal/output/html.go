package output

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/henno/mikrotik-network-transparency/internal/topology"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Network Topology - {{.Title}}</title>
    <script type="text/javascript" src="https://unpkg.com/vis-network/standalone/umd/vis-network.min.js"></script>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: #f5f5f5;
            color: #333;
        }

        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 20px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }

        .header h1 {
            font-size: 24px;
            font-weight: 600;
            margin-bottom: 8px;
        }

        .header .info {
            font-size: 14px;
            opacity: 0.9;
        }

        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 20px;
        }

        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
            margin-bottom: 20px;
        }

        .stat-card {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }

        .stat-card .label {
            font-size: 12px;
            text-transform: uppercase;
            color: #888;
            margin-bottom: 5px;
            font-weight: 600;
        }

        .stat-card .value {
            font-size: 28px;
            font-weight: 700;
            color: #667eea;
        }

        #network {
            width: 100%;
            height: 600px;
            background: white;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            border: 1px solid #e0e0e0;
        }

        .legend {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            margin-top: 20px;
        }

        .legend h3 {
            font-size: 16px;
            margin-bottom: 15px;
            color: #333;
        }

        .legend-item {
            display: flex;
            align-items: center;
            margin-bottom: 10px;
        }

        .legend-color {
            width: 20px;
            height: 20px;
            border-radius: 50%;
            margin-right: 10px;
        }

        .legend-label {
            font-size: 14px;
            color: #666;
        }

        .device-info {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            margin-top: 20px;
            display: none;
        }

        .device-info.active {
            display: block;
        }

        .device-info h3 {
            font-size: 18px;
            margin-bottom: 15px;
            color: #333;
        }

        .device-info table {
            width: 100%;
            border-collapse: collapse;
        }

        .device-info td {
            padding: 8px;
            border-bottom: 1px solid #f0f0f0;
        }

        .device-info td:first-child {
            font-weight: 600;
            color: #666;
            width: 150px;
        }

        footer {
            text-align: center;
            padding: 20px;
            color: #888;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="container">
            <h1>🌐 Network Topology Map</h1>
            <div class="info">Generated: {{.Timestamp}} | Scanned Network: {{.NetworkName}}</div>
        </div>
    </div>

    <div class="container">
        <div class="stats">
            <div class="stat-card">
                <div class="label">Total Devices</div>
                <div class="value">{{.DeviceCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">Total Links</div>
                <div class="value">{{.LinkCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">Mikrotik Devices</div>
                <div class="value">{{.MikrotikCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">Other Devices</div>
                <div class="value">{{.OtherCount}}</div>
            </div>
        </div>

        <div id="network"></div>

        <div class="legend">
            <h3>Legend</h3>
            <div class="legend-item">
                <div class="legend-color" style="background: #667eea;"></div>
                <div class="legend-label">Mikrotik Device</div>
            </div>
            <div class="legend-item">
                <div class="legend-color" style="background: #48bb78;"></div>
                <div class="legend-label">Known Device (via LLDP/CDP)</div>
            </div>
            <div class="legend-item">
                <div class="legend-color" style="background: #ed8936;"></div>
                <div class="legend-label">Unknown Device</div>
            </div>
        </div>

        <div id="device-info" class="device-info">
            <h3>Device Information</h3>
            <table id="device-details"></table>
        </div>
    </div>

    <footer>
        Generated by Mikrotik Network Transparency Tool
    </footer>

    <script type="text/javascript">
        // Network data
        const topologyData = {{.TopologyJSON}};

        // Process nodes
        const nodes = topologyData.devices.map(device => {
            let color = '#ed8936'; // Unknown
            let shape = 'dot';
            let size = 25;

            if (device.type === 'mikrotik') {
                color = '#667eea';
                shape = 'box';
                size = 35;
            } else if (device.name && device.name !== '') {
                color = '#48bb78';
                size = 30;
            }

            return {
                id: device.id,
                label: device.name || device.mac_address || device.ip_address || 'Unknown',
                title: generateTooltip(device),
                color: {
                    background: color,
                    border: darkenColor(color, 20),
                    highlight: {
                        background: lightenColor(color, 20),
                        border: darkenColor(color, 20)
                    }
                },
                shape: shape,
                size: size,
                font: {
                    color: '#ffffff',
                    size: 14,
                    face: 'Arial'
                },
                device: device
            };
        });

        // Process edges
        const edges = topologyData.links.map(link => {
            return {
                id: link.id,
                from: link.source,
                to: link.target,
                label: link.label || '',
                arrows: {
                    to: {
                        enabled: true,
                        scaleFactor: 0.5
                    }
                },
                font: {
                    size: 11,
                    align: 'middle',
                    background: '#ffffff',
                    strokeWidth: 0
                },
                color: {
                    color: '#999999',
                    highlight: '#667eea'
                },
                width: 2,
                smooth: {
                    type: 'curvedCW',
                    roundness: 0.2
                }
            };
        });

        // Create network
        const container = document.getElementById('network');
        const data = { nodes: new vis.DataSet(nodes), edges: new vis.DataSet(edges) };
        const options = {
            physics: {
                enabled: true,
                stabilization: {
                    enabled: true,
                    iterations: 200
                },
                barnesHut: {
                    gravitationalConstant: -2000,
                    centralGravity: 0.3,
                    springLength: 150,
                    springConstant: 0.04
                }
            },
            interaction: {
                hover: true,
                tooltipDelay: 100,
                navigationButtons: true,
                keyboard: true
            },
            manipulation: false
        };

        const network = new vis.Network(container, data, options);

        // Device click handler
        network.on("click", function(params) {
            if (params.nodes.length > 0) {
                const nodeId = params.nodes[0];
                const node = nodes.find(n => n.id === nodeId);
                if (node) {
                    showDeviceInfo(node.device);
                }
            }
        });

        // Helper functions
        function generateTooltip(device) {
            let tooltip = '<b>' + (device.name || 'Unknown Device') + '</b><br>';
            if (device.type) tooltip += 'Type: ' + device.type + '<br>';
            if (device.ip_address) tooltip += 'IP: ' + device.ip_address + '<br>';
            if (device.mac_address) tooltip += 'MAC: ' + device.mac_address + '<br>';
            if (device.model) tooltip += 'Model: ' + device.model + '<br>';
            return tooltip;
        }

        function showDeviceInfo(device) {
            const infoDiv = document.getElementById('device-info');
            const detailsTable = document.getElementById('device-details');

            let html = '';
            html += '<tr><td>Name</td><td>' + (device.name || 'Unknown') + '</td></tr>';
            html += '<tr><td>Type</td><td>' + (device.type || 'Unknown') + '</td></tr>';
            if (device.ip_address) html += '<tr><td>IP Address</td><td>' + device.ip_address + '</td></tr>';
            if (device.mac_address) html += '<tr><td>MAC Address</td><td>' + device.mac_address + '</td></tr>';
            if (device.model) html += '<tr><td>Model</td><td>' + device.model + '</td></tr>';
            if (device.vendor) html += '<tr><td>Vendor</td><td>' + device.vendor + '</td></tr>';

            detailsTable.innerHTML = html;
            infoDiv.classList.add('active');
        }

        function darkenColor(color, percent) {
            const num = parseInt(color.replace("#",""), 16);
            const amt = Math.round(2.55 * percent);
            const R = (num >> 16) - amt;
            const G = (num >> 8 & 0x00FF) - amt;
            const B = (num & 0x0000FF) - amt;
            return "#" + (0x1000000 + (R<255?R<1?0:R:255)*0x10000 +
                (G<255?G<1?0:G:255)*0x100 + (B<255?B<1?0:B:255))
                .toString(16).slice(1);
        }

        function lightenColor(color, percent) {
            const num = parseInt(color.replace("#",""), 16);
            const amt = Math.round(2.55 * percent);
            const R = (num >> 16) + amt;
            const G = (num >> 8 & 0x00FF) + amt;
            const B = (num & 0x0000FF) + amt;
            return "#" + (0x1000000 + (R<255?R<1?0:R:255)*0x10000 +
                (G<255?G<1?0:G:255)*0x100 + (B<255?B<1?0:B:255))
                .toString(16).slice(1);
        }
    </script>
</body>
</html>
`

// TemplateData contains data for the HTML template
type TemplateData struct {
	Title         string
	Timestamp     string
	NetworkName   string
	DeviceCount   int
	LinkCount     int
	MikrotikCount int
	OtherCount    int
	TopologyJSON  template.JS
}

// GenerateHTML generates a standalone HTML file with network topology visualization
func GenerateHTML(topo *topology.Topology, outputPath string, networkName string) error {
	// Count device types
	mikrotikCount := 0
	for _, device := range topo.Devices {
		if device.Type == "mikrotik" {
			mikrotikCount++
		}
	}

	// Marshal topology to JSON
	jsonData, err := json.MarshalIndent(topo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal topology to JSON: %w", err)
	}

	// Prepare template data
	data := TemplateData{
		Title:         "Network Topology",
		Timestamp:     time.Now().Format("2006-01-02 15:04:05"),
		NetworkName:   networkName,
		DeviceCount:   len(topo.Devices),
		LinkCount:     len(topo.Links),
		MikrotikCount: mikrotikCount,
		OtherCount:    len(topo.Devices) - mikrotikCount,
		TopologyJSON:  template.JS(jsonData),
	}

	// Parse template
	tmpl, err := template.New("html").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}

	// Create output file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Execute template
	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}
