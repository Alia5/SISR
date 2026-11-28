package tray

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"fyne.io/systray"
	"github.com/Alia5/SISR/sdl"
	"github.com/Alia5/SISR/tray/battery"
)

const batteryPollInterval = time.Second

func (t *tray) watchBattery(ctx context.Context) {
	ticker := time.NewTicker(batteryPollInterval)
	defer ticker.Stop()

	var shown []battery.Level
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			levels := t.batteryLevels()
			if slices.Equal(levels, shown) {
				continue
			}
			slog.Debug("Controller battery levels changed", "levels", levels)
			showBatteryLevels(levels)
			shown = levels
		}
	}
}

func (t *tray) batteryLevels() []battery.Level {
	t.Config.Lock()
	enabled := t.Config.Battery
	t.Config.Unlock()
	if !enabled {
		return nil
	}

	var levels []battery.Level
	for _, dev := range t.DeviceStore.Devices() {
		dev.Lock()
		level, ok := gamepadBatteryLevel(dev.RealGamepad)
		dev.Unlock()
		if ok {
			levels = append(levels, level)
		}
	}
	slices.SortFunc(levels, battery.Compare) // lowest first
	return levels
}

func gamepadBatteryLevel(gp *sdl.Gamepad) (battery.Level, bool) {
	// the battery state of Steam virtual gamepads is not necessarily the one of the real controller
	if gp == nil || gp.GetSteamHandle() != 0 {
		return battery.Level{}, false
	}

	state, percent := gp.PowerInfo()
	if percent < 0 {
		return battery.Level{}, false
	}

	level := battery.Level{Name: gp.Name(), Percent: percent}
	switch state {
	case sdl.PowerStateOnBattery, sdl.PowerStateUnknown:
		level.State = battery.Discharging
	case sdl.PowerStateCharging:
		level.State = battery.Charging
	case sdl.PowerStateCharged:
		level.State = battery.Charged
	default:
		return battery.Level{}, false
	}
	return level, true
}

func showBatteryLevels(levels []battery.Level) {
	systray.SetTooltip(battery.Tooltip(defaultTooltip, levels))
	if len(levels) == 0 {
		setDefaultIcon()
		return
	}

	icon, err := battery.Icon(levels[0])
	if err != nil {
		if !errors.Is(err, errors.ErrUnsupported) {
			slog.Error("Failed to render battery tray icon", "error", err)
		}
		setDefaultIcon()
		return
	}
	systray.SetIcon(icon)
}
