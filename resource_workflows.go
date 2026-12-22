package signsecure

import (
	"context"
	"net/http"
)

type WorkflowDefinition struct {
	ID                     string            `json:"id"`
	OrganizationID         *string           `json:"organizationId"`
	Name                   string            `json:"name"`
	Description            *string           `json:"description"`
	Status                 string            `json:"status"`
	OwnerID                string            `json:"ownerId"`
	CustodianUserID        string            `json:"custodianUserId"`
	LatestPublishedVersion *int              `json:"latestPublishedVersion"`
	CreatedAt              string            `json:"createdAt"`
	UpdatedAt              string            `json:"updatedAt"`
	Versions               []WorkflowVersion `json:"versions,omitempty"`
}

type WorkflowVersion struct {
	ID                   string         `json:"id"`
	WorkflowDefinitionID string         `json:"workflowDefinitionId"`
	Version              int            `json:"version"`
	Status               string         `json:"status"`
	Config               map[string]any `json:"config"`
	CreatedByID          string         `json:"createdById"`
	PublishedByID        *string        `json:"publishedById"`
	PublishedAt          *string        `json:"publishedAt"`
	CreatedAt            string         `json:"createdAt"`
	UpdatedAt            string         `json:"updatedAt"`
}

type WorkflowDispatch struct {
	Attempted bool   `json:"attempted"`
	Success   *bool  `json:"success,omitempty"`
	Error     string `json:"error,omitempty"`
}

type WorkflowRun struct {
	Dispatch             *WorkflowDispatch `json:"dispatch,omitempty"`
	EnvelopeID           string            `json:"envelopeId"`
	WorkflowDefinitionID string            `json:"workflowDefinitionId"`
	WorkflowVersionID    string            `json:"workflowVersionId"`
	ApprovalStatus       string            `json:"approvalStatus"`
}

type workflowListResponse struct {
	Items []WorkflowDefinition `json:"items"`
}

type WorkflowsClient struct{ client *Client }

func (r *WorkflowsClient) List(ctx context.Context) ([]WorkflowDefinition, error) {
	var out workflowListResponse
	err := r.client.transport.do(ctx, request{method: http.MethodGet, path: "/workflows"}, &out)
	return out.Items, err
}

func (r *WorkflowsClient) Create(ctx context.Context, body map[string]any) (map[string]any, error) {
	var out map[string]any
	err := r.client.transport.do(ctx, request{method: http.MethodPost, path: "/workflows", body: body}, &out)
	return out, err
}

func (r *WorkflowsClient) Get(ctx context.Context, id string) (*WorkflowDefinition, error) {
	var out WorkflowDefinition
	err := r.client.transport.do(ctx, request{method: http.MethodGet, path: "/workflows/" + escapePath(id)}, &out)
	return &out, err
}

func (r *WorkflowsClient) Update(ctx context.Context, id string, body map[string]any) (*WorkflowDefinition, error) {
	var out WorkflowDefinition
	err := r.client.transport.do(ctx, request{method: http.MethodPatch, path: "/workflows/" + escapePath(id), body: body}, &out)
	return &out, err
}

func (r *WorkflowsClient) Publish(ctx context.Context, id string) (*WorkflowVersion, error) {
	var out WorkflowVersion
	err := r.client.transport.do(ctx, request{method: http.MethodPost, path: "/workflows/" + escapePath(id) + "/publish"}, &out)
	return &out, err
}

func (r *WorkflowsClient) Run(ctx context.Context, id string, body map[string]any) (*WorkflowRun, error) {
	var out WorkflowRun
	err := r.client.transport.do(ctx, request{method: http.MethodPost, path: "/workflows/" + escapePath(id) + "/runs", body: body}, &out)
	return &out, err
}
