package model

import "time"

type ApproverGroup struct {
	Id                string    `json:"id"`
	ExperimenterId    string    `json:"experimenter_id"`
	Approvers         []string  `json:"approvers"`
	ApprovalThreshold int       `json:"approval_threshold"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
