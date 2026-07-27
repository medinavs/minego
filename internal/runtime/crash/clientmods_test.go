package crash

import (
	"strings"
	"testing"
)

func TestSuspectClientJars(t *testing.T) {
	report := `
-- MOD itemphysiclite --
	Mod File: /C:/Users/x/servers/pack/mods/ItemPhysicLite_FORGE_v1.6.6_mc1.20.1.jar
	Exception message: java.lang.RuntimeException: Attempted to load class net/minecraft/client/Minecraft for invalid dist DEDICATED_SERVER
Stacktrace:
	at team.creative.itemphysiclite.ItemPhysicLite.<clinit>(ItemPhysicLite.java:38) ~[ItemPhysicLite_FORGE_v1.6.6_mc1.20.1.jar%23549!/:1.6.6] {re:classloading}

-- MOD entity_model_features --
	Mod File: /C:/Users/x/servers/pack/mods/entity_model_features_forge_1.20.1-2.2.jar
	Exception message: java.lang.UnsupportedOperationException: Attempting to load a clientside only mod [EMF] on the server, refusing

-- MOD framework --
	Mod File: /C:/Users/x/servers/pack/mods/framework-forge-1.20.1-0.7.15.jar
	Exception message: java.lang.RuntimeException: Attempted to load class net/minecraft/client/gui/screens/Screen for invalid dist DEDICATED_SERVER
Stacktrace:
	at com.mrcrayfish.controllable.client.settings.InputLibrary.<clinit>(InputLibrary.java:14) ~[controllable-forge-1.20.1-0.21.7.jar%23451!/:1.20.1-0.21.7] {re:classloading}
	at com.mrcrayfish.framework.FrameworkForge.<init>(FrameworkForge.java:50) ~[framework-forge-1.20.1-0.7.15.jar%23521!/:1.20.1-0.7.15] {re:classloading}

-- MOD create --
	Caused by 1: org.spongepowered.asm.mixin.throwables.MixinApplyError: Mixin [shouldersurfing.forge.compat.mixins.json:create.MixinContraptionHandlerClient_6_0_0 from mod shouldersurfing] from phase [DEFAULT] in config [shouldersurfing.forge.compat.mixins.json] FAILED during APPLY
	Mod File: /C:/Users/x/servers/pack/mods/create-1.20.1-6.0.6.jar

-- System Details --
`
	mods := []string{
		"ItemPhysicLite_FORGE_v1.6.6_mc1.20.1.jar",
		"entity_model_features_forge_1.20.1-2.2.jar",
		"controllable-forge-1.20.1-0.21.7.jar",
		"framework-forge-1.20.1-0.7.15.jar",
		"ShoulderSurfing-Forge-1.20.1-4.15.0.jar",
		"create-1.20.1-6.0.6.jar",
		"forge-1.20.1-47.4.22-universal.jar",
	}
	got := SuspectClientJars(report, mods)
	set := map[string]bool{}
	for _, g := range got {
		set[g] = true
	}
	// Client-only culprits — must be disabled.
	for _, want := range []string{
		"ItemPhysicLite_FORGE_v1.6.6_mc1.20.1.jar",
		"entity_model_features_forge_1.20.1-2.2.jar",
		"controllable-forge-1.20.1-0.21.7.jar",
		"ShoulderSurfing-Forge-1.20.1-4.15.0.jar",
	} {
		if !set[want] {
			t.Errorf("expected %s to be flagged; got %v", want, got)
		}
	}
	// Server-fine victims and infrastructure — must NOT be disabled.
	for _, no := range []string{"create-1.20.1-6.0.6.jar", "framework-forge-1.20.1-0.7.15.jar", "forge-1.20.1-47.4.22-universal.jar"} {
		if set[no] {
			t.Errorf("did NOT expect %s to be flagged (it is a victim/infra); got %v", no, got)
		}
	}
	_ = strings.Join(got, ",")
}
