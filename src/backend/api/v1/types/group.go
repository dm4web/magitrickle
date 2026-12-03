package types

import (
	"magitrickle/utils/intID"
)

type GroupsReq struct {
	Groups *[]GroupReq `json:"groups"`
}

type GroupsRes struct {
	Groups *[]GroupRes `json:"groups,omitempty"`
}

type GroupReq struct {
	ID                 *intID.ID `json:"id" example:"0a1b2c3d" swaggertype:"string"`
	Name               string    `json:"name" example:"Routing"`
	Color              string    `json:"color" example:"#ffffff"`
	Interface          string    `json:"interface" example:"nwg0"`
	FallbackInterfaces []string  `json:"fallback_interfaces,omitempty"`
	CheckMode          string    `json:"check_mode,omitempty"`
	CheckTarget        string    `json:"check_target,omitempty"`
	CheckInterval      int       `json:"check_interval,omitempty"`
	CheckTimeout       float64   `json:"check_timeout,omitempty"`
	Enable             *bool     `json:"enable" example:"true" TODO:"Make required after 1.0.0"`
	RulesReq
}

type GroupRes struct {
	ID                 intID.ID `json:"id" example:"0a1b2c3d" swaggertype:"string"`
	Name               string   `json:"name" example:"Routing"`
	Color              string   `json:"color" example:"#ffffff"`
	Interface          string   `json:"interface" example:"nwg0"`
	FallbackInterfaces []string `json:"fallback_interfaces,omitempty"`
	CheckMode          string   `json:"check_mode"`
	CheckTarget        string   `json:"check_target,omitempty"`
	CheckInterval      int      `json:"check_interval,omitempty"`
	CheckTimeout       float64  `json:"check_timeout,omitempty"`
	Enable             bool     `json:"enable" example:"true"`
	RulesRes
}
