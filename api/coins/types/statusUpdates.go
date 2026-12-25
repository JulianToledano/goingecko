package types

import "github.com/JulianToledano/goingecko/v3/api/types"

type StatusUpdates struct {
	StatusUpdates []Status `json:"status_updates"`
}

type Status = types.StatusUpdate

type Project = types.StatusUpdateProject
