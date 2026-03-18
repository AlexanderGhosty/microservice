package hostdetect

import (
	"os"
	"os/exec"
	"strings"
)

// DetectHostType determines the host type: "container", "virtual_machine", or "physical".
func DetectHostType() string {
	// Check for container environment
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return "container"
	}

	if data, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		content := string(data)
		if strings.Contains(content, "docker") ||
			strings.Contains(content, "kubepods") ||
			strings.Contains(content, "containerd") {
			return "container"
		}
	}

	// Check via /run/.containerenv (Podman)
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return "container"
	}

	// Check for virtual machine
	if output, err := exec.Command("systemd-detect-virt").Output(); err == nil {
		result := strings.TrimSpace(string(output))
		if result != "none" && result != "" {
			return "virtual_machine"
		}
	}

	if data, err := os.ReadFile("/sys/class/dmi/id/product_name"); err == nil {
		product := strings.ToLower(strings.TrimSpace(string(data)))
		vmIndicators := []string{"qemu", "kvm", "virtualbox", "vmware", "hyper-v", "xen"}
		for _, indicator := range vmIndicators {
			if strings.Contains(product, indicator) {
				return "virtual_machine"
			}
		}
	}

	return "physical"
}
