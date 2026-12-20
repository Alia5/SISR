package tray

import (
	"context"
	"net/http"

	"github.com/Alia5/SISR/cmd"
	"github.com/danielgtaylor/huma/v2"
)

type TrayBatteryRequest struct {
	Body TrayBattery
}

type TrayBattery struct {
	Enabled bool `json:"enabled"`
}

func Register(a huma.API, c *cmd.SISRContext) {
	huma.Register(a, huma.Operation{
		Method: http.MethodPost,
		Path:   "/api/v1/tray/battery",
	}, setBattery(c))
}

func setBattery(c *cmd.SISRContext) func(ctx context.Context, req *TrayBatteryRequest) (*struct{}, error) {
	return func(ctx context.Context, req *TrayBatteryRequest) (*struct{}, error) {
		c.Config.Lock()
		defer c.Config.Unlock()

		c.Config.Battery = req.Body.Enabled

		return nil, nil
	}
}
