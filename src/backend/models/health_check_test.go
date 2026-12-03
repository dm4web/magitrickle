package models

import (
	"slices"
	"testing"
)

func TestMigrateRoutingProfile(t *testing.T) {
	global := DefaultHealthCheck()
	groups := []*Group{
		{Interface: "tun0", FallbackInterfaces: []string{"tun1"}},
		{Interface: "tun0", FallbackInterfaces: []string{"tun1"}, CheckTarget: "1.1.1.1:443"},
		{Interface: "tun1", FallbackInterfaces: []string{"tun0"}},
		{Interface: "tun0", FallbackInterfaces: []string{"tun1"}, CheckTarget: "8.8.8.8:443"},
		{Interface: "blackhole"},
		{Interface: "tun0", FallbackInterfaces: []string{"tun1"}, CheckMode: CheckModeCustom},
	}
	MigrateRoutingProfile(&global, groups)
	if global.Interface != "tun0" || !slices.Equal(global.FallbackInterfaces, []string{"tun1"}) {
		t.Fatalf("unexpected global profile: %+v", global)
	}
	for i, group := range groups {
		want := CheckModeCustom
		if i < 2 {
			want = CheckModeGlobal
		}
		if group.CheckMode != want {
			t.Fatalf("group %d: mode %q, want %q", i, group.CheckMode, want)
		}
	}
	global.Interface = "tun2"
	global.FallbackInterfaces = []string{"tun3", "tun4"}
	global.Target = "8.8.4.4:443"
	global.Interval = 10
	global.Timeout = 2
	effective := groups[0].EffectiveGroup(global)
	if effective.Interface != global.Interface || !slices.Equal(effective.FallbackInterfaces, global.FallbackInterfaces) ||
		effective.CheckTarget != global.Target || effective.CheckInterval != 10 || effective.CheckTimeout != 2 {
		t.Fatalf("incomplete inheritance: %+v", effective)
	}
	if groups[0].Interface != "tun0" || groups[0].CheckTarget != "" {
		t.Fatal("inheritance modified stored group")
	}
	if groups[4].EffectiveGroup(global).Interface != "blackhole" {
		t.Fatal("blackhole must remain independent")
	}
	if groups[3].EffectiveGroup(global).CheckTarget != "8.8.8.8:443" {
		t.Fatal("custom TCP target overwritten")
	}
}

func TestValidateGlobalInterfaces(t *testing.T) {
	for _, backups := range [][]string{{"tun0"}, {"tun1", "tun1"}, {"blackhole"}, {""}} {
		config := DefaultHealthCheck()
		config.Interface = "tun0"
		config.FallbackInterfaces = backups
		if config.Validate(false) == nil {
			t.Fatalf("accepted invalid backup list: %v", backups)
		}
	}
}
