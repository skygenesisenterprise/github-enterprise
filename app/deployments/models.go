package deployments

import (
	"time"
)

type Deployment struct {
	ID                   string    `json:"id"`
	RepositoryID         int64     `json:"repository_id"`
	RepositoryName       string    `json:"repository_name"`
	OwnerLogin           string    `json:"owner_login"`
	Ref                  string    `json:"ref"`
	SHA                  string    `json:"sha"`
	Environment          string    `json:"environment"`
	InstallationID       int64     `json:"installation_id"`
	AuthorizationStatus  string    `json:"authorization_status"`
	AuthorizationMessage string    `json:"authorization_message"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type DeploymentAuthorizationRequest struct {
	RepositoryID   int64  `json:"repository_id" binding:"required"`
	RepositoryName string `json:"repository_name" binding:"required"`
	OwnerLogin     string `json:"owner_login" binding:"required"`
	Ref            string `json:"ref" binding:"required"`
	SHA            string `json:"sha"`
	Environment    string `json:"environment" binding:"required"`
	InstallationID int64  `json:"installation_id"`
}

type DeploymentAuthorizationResponse struct {
	DeploymentID         string `json:"deployment_id"`
	AuthorizationStatus  string `json:"authorization_status"`
	AuthorizationMessage string `json:"authorization_message"`
}

const (
	AuthorizationStatusApproved = "approved"
	AuthorizationStatusRejected = "rejected"
	AuthorizationStatusPending  = "pending"
)
