package main

import (
	"bufio"
	"os"
	"strings"
)

func isRunningInVM() bool {
	dmiFiles := []string{
		"/sys/class/dmi/id/product_name",
		"/sys/class/dmi/id/sys_vendor",
		"/sys/class/dmi/id/board_vendor",
		"/sys/class/dmi/id/bios_vendor",
		"/sys/class/dmi/id/product_version",
	}

	vmStrings := []string{
		"vmware", "virtualbox", "qemu", "kvm", "xen", "bochs",
		"innotek", "parallels", "microsoft corporation", "hyper-v",
		"virtual machine", "vbox", "bhyve", "amazon ec2",
	}

	for _, file := range dmiFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		content := strings.ToLower(string(data))
		for _, s := range vmStrings {
			if strings.Contains(content, s) {
				return true
			}
		}
	}

	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.ToLower(scanner.Text())
			if strings.Contains(line, "hypervisor") {
				return true
			}
			for _, s := range []string{"qemu", "kvm", "vmware", "virtualbox", "xen"} {
				if strings.Contains(line, s) {
					return true
				}
			}
		}
	}

	virtDevices := []string{
		"/dev/vboxguest",
		"/dev/vboxuser",
		"/dev/vmci",
		"/dev/vmmon",
		"/sys/bus/pci/devices/0000:00:01.1",
	}
	for _, dev := range virtDevices {
		if _, err := os.Stat(dev); err == nil {
			return true
		}
	}

	if data, err := os.ReadFile("/proc/modules"); err == nil {
		mod := strings.ToLower(string(data))
		if strings.Contains(mod, "vboxguest") ||
			strings.Contains(mod, "vmw_balloon") ||
			strings.Contains(mod, "virtio") {
			return true
		}
	}

	return false
}
