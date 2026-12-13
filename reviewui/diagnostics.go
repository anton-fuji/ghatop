package reviewui

import "os"

// DisplayDiagnostics reports terminal colour support and the configured mouse
// setting without opening a terminal or exposing config contents or paths.
type DisplayDiagnostics struct {
	TrueColor, ConfigValid, Mouse bool
}

// InspectDisplay applies the same configuration lookup and mouse precedence
// as Run. Mouse is meaningful only when ConfigValid is true.
func InspectDisplay(configPath string, mouse *bool) DisplayDiagnostics {
	config, err := loadConfiguredTheme(configPath, "")
	return DisplayDiagnostics{
		TrueColor:   terminalPalette(os.Getenv("TERM"), os.Getenv("COLORTERM")) != nil,
		ConfigValid: err == nil,
		Mouse:       config.mouseEnabled(mouse),
	}
}
