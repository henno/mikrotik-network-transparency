package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/henno/mikrotik-network-transparency/internal/discovery"
	"github.com/henno/mikrotik-network-transparency/internal/discovery/mikrotik"
	"github.com/henno/mikrotik-network-transparency/internal/output"
	"github.com/henno/mikrotik-network-transparency/internal/topology"
	"gopkg.in/yaml.v3"
)

const banner = `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║   🌐  Network Topology Scanner                           ║
║   Mikrotik Network Transparency Tool                     ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
`

func main() {
	// Command line flags
	configPath := flag.String("config", "config/devices.yaml", "Path to config file")
	outputPath := flag.String("output", "network-topology.html", "Path to output HTML file")
	networkName := flag.String("name", "My Network", "Network name for display")
	flag.Parse()

	// Print banner
	fmt.Println(banner)

	// Load config
	fmt.Printf("📋 Loading configuration from %s...\n", *configPath)
	config, err := loadConfig(*configPath)
	if err != nil {
		fmt.Printf("❌ Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Count enabled devices
	enabledCount := 0
	for _, dev := range config.Devices {
		if dev.Enabled {
			enabledCount++
		}
	}
	fmt.Printf("✅ Loaded %d device(s) (%d enabled)\n\n", len(config.Devices), enabledCount)

	// Create topology
	topo := topology.NewTopology()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Discover devices
	for _, deviceConfig := range config.Devices {
		if !deviceConfig.Enabled {
			fmt.Printf("⏭️  Skipping disabled device: %s\n\n", deviceConfig.Name)
			continue
		}

		// Create discoverer based on device type
		var discoverer discovery.Discoverer
		switch deviceConfig.Type {
		case "mikrotik":
			discoverer = mikrotik.New(deviceConfig)
		default:
			fmt.Printf("⚠️  Unsupported device type '%s' for %s\n\n", deviceConfig.Type, deviceConfig.Name)
			continue
		}

		// Run discovery
		fmt.Printf("🔎 Starting discovery for %s...\n", deviceConfig.Name)
		deviceTopo, err := discoverer.Discover(ctx)
		if err != nil {
			fmt.Printf("❌ Discovery failed for %s: %v\n\n", deviceConfig.Name, err)
			continue
		}

		// Merge topology
		for _, device := range deviceTopo.Devices {
			topo.AddDevice(device)
		}
		for _, link := range deviceTopo.Links {
			topo.AddLink(link)
		}

		fmt.Printf("✅ Discovery completed for %s\n\n", deviceConfig.Name)
	}

	// Print summary
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("📊 DISCOVERY SUMMARY")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("Total Devices Found: %d\n", len(topo.Devices))
	fmt.Printf("Total Links Found:   %d\n\n", len(topo.Links))

	// Print devices
	if len(topo.Devices) > 0 {
		fmt.Println("📱 DISCOVERED DEVICES:")
		fmt.Println("───────────────────────────────────────────────────────────")
		for i, device := range topo.Devices {
			fmt.Printf("%d. %s\n", i+1, device.Name)
			fmt.Printf("   Type:   %s\n", device.Type)
			if device.IPAddr != "" {
				fmt.Printf("   IP:     %s\n", device.IPAddr)
			}
			if device.MACAddr != "" {
				fmt.Printf("   MAC:    %s\n", device.MACAddr)
			}
			if device.Model != "" {
				fmt.Printf("   Model:  %s\n", device.Model)
			}
			if device.Vendor != "" {
				fmt.Printf("   Vendor: %s\n", device.Vendor)
			}
			fmt.Println()
		}
	}

	// Print links
	if len(topo.Links) > 0 {
		fmt.Println("🔗 DISCOVERED LINKS:")
		fmt.Println("───────────────────────────────────────────────────────────")
		for i, link := range topo.Links {
			sourceDevice := topo.GetDevice(link.SourceID)
			targetDevice := topo.GetDevice(link.TargetID)

			sourceName := "Unknown"
			if sourceDevice != nil {
				sourceName = sourceDevice.Name
			}
			targetName := "Unknown"
			if targetDevice != nil {
				targetName = targetDevice.Name
			}

			fmt.Printf("%d. %s", i+1, sourceName)
			if link.SourcePort != "" {
				fmt.Printf(" [%s]", link.SourcePort)
			}
			fmt.Printf(" → %s", targetName)
			if link.TargetPort != "" {
				fmt.Printf(" [%s]", link.TargetPort)
			}
			if link.Protocol != "" {
				fmt.Printf(" (via %s)", link.Protocol)
			}
			fmt.Println()
		}
		fmt.Println()
	}

	// Generate HTML output
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("📄 Generating HTML visualization...\n")

	absOutputPath, err := filepath.Abs(*outputPath)
	if err != nil {
		absOutputPath = *outputPath
	}

	err = output.GenerateHTML(topo, *outputPath, *networkName)
	if err != nil {
		fmt.Printf("❌ Error generating HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ HTML file generated: %s\n", absOutputPath)
	fmt.Printf("\n💡 Open the HTML file in your browser to view the network topology!\n")
	fmt.Printf("   You can open it with: open %s\n\n", *outputPath)

	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("✨ Scan completed successfully!")
	fmt.Println("═══════════════════════════════════════════════════════════")
}

// loadConfig loads the configuration from a YAML file
func loadConfig(path string) (*discovery.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config discovery.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}
