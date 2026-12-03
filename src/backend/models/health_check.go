package models

import (
	"fmt"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"
)

type HealthCheckConfig struct {
	Interface          string   `yaml:"interface" json:"interface"`
	FallbackInterfaces []string `yaml:"fallback_interfaces" json:"fallback_interfaces"`
	Target             string   `yaml:"target" json:"target"`
	Interval           int      `yaml:"interval" json:"interval"`
	Timeout            float64  `yaml:"timeout" json:"timeout"`
}

func DefaultHealthCheck() HealthCheckConfig {
	return HealthCheckConfig{Target: "1.1.1.1:443", Interval: 5, Timeout: 1.5}
}

func (c HealthCheckConfig) Validate(allowLegacyTiming bool) error {
	if err := ValidateInterfaces(c.Interface, c.FallbackInterfaces); err != nil {
		return err
	}
	if c.Target != "" {
		host, port, err := net.SplitHostPort(c.Target)
		number, portErr := strconv.Atoi(port)
		if err != nil || net.ParseIP(host) == nil || portErr != nil || number < 1 || number > 65535 {
			return fmt.Errorf("check_target must be an IP:port (IPv6 in brackets)")
		}
	}
	if c.Interval < 0 || c.Interval > 300 || (!allowLegacyTiming && c.Interval == 0) {
		return fmt.Errorf("check_interval must be between 1 and 300 seconds")
	}
	if c.Timeout < 0 || (c.Timeout < 0.1 && (!allowLegacyTiming || c.Timeout != 0)) || c.Timeout > 30 || math.IsNaN(c.Timeout) || math.IsInf(c.Timeout, 0) {
		return fmt.Errorf("check_timeout must be between 0.1 and 30 seconds")
	}
	return nil
}

func ValidateInterfaces(primary string, backups []string) error {
	if strings.TrimSpace(primary) != primary || (len(backups) > 0 && (primary == "" || primary == "blackhole")) {
		return fmt.Errorf("invalid primary interface")
	}
	seen := map[string]bool{primary: true}
	for _, name := range backups {
		if name == "" || name == "blackhole" || strings.TrimSpace(name) != name || seen[name] {
			return fmt.Errorf("invalid or duplicate fallback interface %q", name)
		}
		seen[name] = true
	}
	return nil
}

const (
	CheckModeGlobal = "global"
	CheckModeCustom = "custom"
)

func (g *Group) EffectiveCheckMode() string {
	if g.CheckMode != "" {
		return g.CheckMode
	}
	return CheckModeCustom
}

func (g *Group) EffectiveGroup(global HealthCheckConfig) *Group {
	if g.EffectiveCheckMode() != CheckModeGlobal {
		return g
	}
	effective := *g
	if global.Interface != "" {
		effective.Interface = global.Interface
		effective.FallbackInterfaces = global.FallbackInterfaces
	}
	effective.CheckTarget, effective.CheckInterval, effective.CheckTimeout = global.Target, global.Interval, global.Timeout
	return &effective
}

// Migrate matching legacy groups without changing their interface order.
func MigrateRoutingProfile(global *HealthCheckConfig, groups []*Group) {
	if global.Interface == "" {
		best := 0
		for _, candidate := range groups {
			if candidate.CheckMode != "" || candidate.Interface == "" || candidate.Interface == "blackhole" || ValidateInterfaces(candidate.Interface, candidate.FallbackInterfaces) != nil {
				continue
			}
			count := 0
			for _, group := range groups {
				if group.CheckMode == "" && group.Interface == candidate.Interface && slices.Equal(group.FallbackInterfaces, candidate.FallbackInterfaces) {
					count++
				}
			}
			if count > best {
				best = count
				global.Interface = candidate.Interface
				global.FallbackInterfaces = slices.Clone(candidate.FallbackInterfaces)
			}
		}
	}
	for _, group := range groups {
		if group.CheckMode != "" {
			continue
		}
		if global.Interface != "" && group.Interface == global.Interface &&
			slices.Equal(group.FallbackInterfaces, global.FallbackInterfaces) &&
			(group.CheckTarget == "" || group.CheckTarget == global.Target) &&
			(group.CheckInterval == 0 || group.CheckInterval == global.Interval) &&
			(group.CheckTimeout == 0 || group.CheckTimeout == global.Timeout) {
			group.CheckMode = CheckModeGlobal
		} else {
			group.CheckMode = CheckModeCustom
		}
	}
}

func (g *Group) EffectiveHealthCheck(global HealthCheckConfig) HealthCheckConfig {
	if g.EffectiveCheckMode() == CheckModeGlobal {
		return global
	}
	defaults := DefaultHealthCheck()
	c := HealthCheckConfig{Target: g.CheckTarget, Interval: g.CheckInterval, Timeout: g.CheckTimeout}
	if c.Interval == 0 {
		c.Interval = defaults.Interval
	}
	if c.Timeout == 0 {
		c.Timeout = defaults.Timeout
	}
	return c
}
