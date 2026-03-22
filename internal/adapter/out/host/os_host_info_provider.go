package host

import (
	"context"
	"net"
	"os"
	"runtime"

	gohost "github.com/shirou/gopsutil/v3/host"

	"github.com/monitoring-mvp/vm-agent/internal/domain/valueobject"
)

type OSHostInfoProvider struct {
	agentID      string
	environment  string
	agentVersion string
}

func NewOSHostInfoProvider(agentID, environment, agentVersion string) *OSHostInfoProvider {
	return &OSHostInfoProvider{
		agentID:      agentID,
		environment:  environment,
		agentVersion: agentVersion,
	}
}

func (p *OSHostInfoProvider) Get(ctx context.Context) (valueobject.HostInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = ""
	}

	info := valueobject.HostInfo{
		AgentID:      p.agentID,
		Hostname:     hostname,
		IPAddress:    firstNonLoopbackIPv4(),
		Architecture: runtime.GOARCH,
		Environment:  p.environment,
		AgentVersion: p.agentVersion,
	}

	hInfo, err := gohost.InfoWithContext(ctx)
	if err == nil && hInfo != nil {
		info.OSName = hInfo.Platform
		info.OSVersion = hInfo.PlatformVersion
	}

	return info, nil
}

func firstNonLoopbackIPv4() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() {
			continue
		}

		if ip4 := ipNet.IP.To4(); ip4 != nil {
			return ip4.String()
		}
	}

	return ""
}
