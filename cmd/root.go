package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	configFile string
	Version    = "dev"
)

// Config represents the goturn configuration
type Config struct {
	Tunnels []TunnelConfig `yaml:"tunnels"`
}

// TunnelConfig represents a single tunnel configuration
type TunnelConfig struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

var rootCmd = &cobra.Command{
	Use:   "goturn",
	Short: "Goturn - Quick Cloudflare Tunnel manager",
	Long: `Goturn manages temporary Cloudflare tunnels for local development.

Configure your tunnels in goturn.yaml and run 'goturn' to start them all.
Each tunnel gets a unique trycloudflare.com URL.`,
	Version: Version,
	Run:     runTunnels,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "Config file (default: ./goturn.yaml or ~/.goturn.yaml)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func findConfig() string {
	if configFile != "" {
		return configFile
	}

	// Check current directory
	if _, err := os.Stat("goturn.yaml"); err == nil {
		return "goturn.yaml"
	}

	// Check home directory
	home, err := os.UserHomeDir()
	if err == nil {
		homePath := filepath.Join(home, ".goturn.yaml")
		if _, err := os.Stat(homePath); err == nil {
			return homePath
		}
	}

	return ""
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func runTunnels(cmd *cobra.Command, args []string) {
	configPath := findConfig()
	if configPath == "" {
		fmt.Println("No config file found. Create goturn.yaml:")
		fmt.Println("")
		fmt.Println("tunnels:")
		fmt.Println("  - name: hae")
		fmt.Println("    url: https://hae.test")
		fmt.Println("  - name: caniid")
		fmt.Println("    url: https://caniid.test")
		os.Exit(1)
	}

	config, err := loadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	if len(config.Tunnels) == 0 {
		fmt.Println("No tunnels configured in", configPath)
		os.Exit(1)
	}

	// Check if cloudflared is installed
	if _, err := exec.LookPath("cloudflared"); err != nil {
		fmt.Fprintln(os.Stderr, "Error: cloudflared not found. Install it:")
		fmt.Fprintln(os.Stderr, "  brew install cloudflared")
		os.Exit(1)
	}

	fmt.Printf("Starting %d tunnel(s)...\n\n", len(config.Tunnels))

	var wg sync.WaitGroup
	processes := make([]*exec.Cmd, 0, len(config.Tunnels))
	urlChan := make(chan tunnelResult, len(config.Tunnels))

	// Handle Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nShutting down tunnels...")
		for _, p := range processes {
			if p.Process != nil {
				p.Process.Kill()
			}
		}
		os.Exit(0)
	}()

	// Start all tunnels
	for _, tunnel := range config.Tunnels {
		wg.Add(1)
		proc := startTunnel(tunnel, &wg, urlChan)
		if proc != nil {
			processes = append(processes, proc)
		}
	}

	// Collect results
	go func() {
		wg.Wait()
		close(urlChan)
	}()

	// Print URLs as they become available
	results := make([]tunnelResult, 0)
	for result := range urlChan {
		results = append(results, result)
	}

	// Print summary
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("Tunnel URLs:")
	fmt.Println(strings.Repeat("-", 60))
	for _, r := range results {
		if r.err != nil {
			fmt.Printf("  %-15s ERROR: %v\n", r.name, r.err)
		} else {
			fmt.Printf("  %-15s %s\n", r.name, r.url)
			fmt.Printf("  %-15s → %s\n", "", r.localURL)
		}
	}
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\nPress Ctrl+C to stop all tunnels")

	// Wait forever
	select {}
}

type tunnelResult struct {
	name     string
	url      string
	localURL string
	err      error
}

func startTunnel(tunnel TunnelConfig, wg *sync.WaitGroup, resultChan chan<- tunnelResult) *exec.Cmd {
	cmd := exec.Command("cloudflared", "tunnel", "--url", tunnel.URL)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		resultChan <- tunnelResult{name: tunnel.Name, err: err}
		wg.Done()
		return nil
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		resultChan <- tunnelResult{name: tunnel.Name, err: err}
		wg.Done()
		return nil
	}

	if err := cmd.Start(); err != nil {
		resultChan <- tunnelResult{name: tunnel.Name, err: err}
		wg.Done()
		return nil
	}

	// Parse output to find the URL
	go func() {
		defer wg.Done()

		urlRegex := regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)
		scanner := bufio.NewScanner(stderr)

		for scanner.Scan() {
			line := scanner.Text()
			if matches := urlRegex.FindString(line); matches != "" {
				fmt.Printf("[%s] Tunnel ready: %s\n", tunnel.Name, matches)
				resultChan <- tunnelResult{
					name:     tunnel.Name,
					url:      matches,
					localURL: tunnel.URL,
				}
				break
			}
		}

		// Keep reading to prevent buffer fill
		go func() {
			for scanner.Scan() {
			}
		}()
		go func() {
			stdoutScanner := bufio.NewScanner(stdout)
			for stdoutScanner.Scan() {
			}
		}()
	}()

	return cmd
}
