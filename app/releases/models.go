package releases

import (
	"time"
)

type Release struct {
	ID                string    `json:"id"`
	RepositoryID      int64     `json:"repository_id"`
	RepositoryName    string    `json:"repository_name"`
	OwnerLogin        string    `json:"owner_login"`
	TagName           string    `json:"tag_name"`
	TargetCommitish   string    `json:"target_commitish"`
	InstallationID    int64     `json:"installation_id"`
	ValidationStatus  string    `json:"validation_status"`
	ValidationMessage string    `json:"validation_message"`
	CreatedAt         time.Time `json:"created_at"`
}

type ReleaseValidationRequest struct {
	RepositoryID    int64  `json:"repository_id" binding:"required"`
	RepositoryName  string `json:"repository_name" binding:"required"`
	OwnerLogin      string `json:"owner_login" binding:"required"`
	TagName         string `json:"tag_name" binding:"required"`
	TargetCommitish string `json:"target_commitish"`
	InstallationID  int64  `json:"installation_id"`
}

type ReleaseValidationResponse struct {
	ReleaseID         string `json:"release_id"`
	ValidationStatus  string `json:"validation_status"`
	ValidationMessage string `json:"validation_message"`
}

const (
	ValidationStatusApproved = "approved"
	ValidationStatusRejected = "rejected"
	ValidationStatusPending  = "pending"
)
