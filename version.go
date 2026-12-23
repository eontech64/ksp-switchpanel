package main

import "ksp-switchpanel/internal/version"

// version is the single source of truth; defined in internal/version/version.go.
const appVersion = version.Version

// Changelog:
// 0.1.0 - Switch panel support via hidapi (IOKit on macOS) + kRPC bridge
// 0.2.0 - Radio panel support with telemetry displays (4x5 digits)
// 0.3.0 - Both panels optional; initial switch state read on startup
// 0.4.0 - Navball speed (surface/orbital m/s); fixed body reference frame
// 0.5.0 - NAV1: speed in knots (navball); version printed on startup
// 0.6.0 - Altitude in km (1 decimal) to handle >99km without overflow
// 0.7.0 - Switch actions and radio display modes configurable via panels.toml
// 0.8.0 - Auto-reconnect kRPC and re-acquire vessel between missions
// 0.9.0 - GUI binary (ksp-switchpanel-ui) with status window; kRPC retry 1s
// 1.0.0 - Rotary → SAS mode; MechJeb AP integration; switch memory; panels blank on disconnect
// 1.1.0 - Multi panel (Flight Multi Panel) support: AP/HDG/ALT/VS/IAS holds + encoder + display
// 1.2.0 - Hot-plug: starts without any panel connected; panels detected/recovered automatically
// 1.2.1 - Fix HDG hold: enable RollHold alongside HeadingHold so MechJeb actually banks the plane
// 1.2.2 - AT=OFF mode: multi panel buttons select SmartASS SAS modes instead of airplane AP
// 1.2.3 - Radio panel shows clock (DD.MM / YYYY / HH.MM / SS) while kRPC is disconnected
// 1.2.4 - Fix action group indexing: kRPC is 0-based so config 1-10 now maps to KSP AG1-AG10
// 1.2.5 - SmartASS mode buttons enable SAS; toggling off disables SAS
// 1.2.6 - Navball second screen: cmd/navball SSE server + Three.js page (port 8585)
// 1.2.7 - Fix SmartASS SAS enable: set SAS before Update() so MechJeb doesn't override it
// 1.2.8 - SmartASS: ForceRoll=true + SurfaceRoll=0 to stop vessel spinning on its own axis
// 1.2.9 - SmartASS: guard APR/REV — log and skip if no target selected; log iface on activate
// 1.2.10 - SmartASS HDG/NAV follow current interface: Target pro/retrograde when in Target mode
// 1.2.11 - Fix action group indexing (kRPC group 1-9 = AG1-AG9, group 0 = AG10); add "lights" action
// 1.2.12 - Remap panels.toml (PANEL → lights, ALT → AG10); add AG bounds check + logging in CLI
// 1.2.13 - Encoders start from vessel's real thrust limits; remove unused handleMultiSmartASS
// 1.2.14 - Fix nil-pointer panic on thrust limits: krpc-go list results lack a client
// 1.2.15 - Requires kRPC 0.8: krpc-go fork speaks protocol v2; MechJeb service from kRPC (AircraftAutopilot, Ready)
// 1.2.16 - Requires kRPC 0.9: krpc-go fork speaks protocol v3
// 1.2.17 - Fix panic waiting for a vessel: kRPC 0.9 returns nil ActiveVessel outside flight
