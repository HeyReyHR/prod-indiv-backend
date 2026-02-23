package model

import "time"

type ApproverGroup struct {
	Id                string
	ExperimenterId    string
	Approvers         []string
	ApprovalThreshold int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
