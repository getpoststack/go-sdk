package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// WorkflowsResource exposes /workflows endpoints.
type WorkflowsResource struct {
	client *Client
}

// WorkflowStatus is the enabled state of a workflow.
type WorkflowStatus string

const (
	WorkflowDraft  WorkflowStatus = "draft"
	WorkflowActive WorkflowStatus = "active"
	WorkflowPaused WorkflowStatus = "paused"
)

// WorkflowTriggerType describes what starts a workflow.
type WorkflowTriggerType string

const (
	WorkflowTriggerContactCreated    WorkflowTriggerType = "contact.created"
	WorkflowTriggerContactSubscribed WorkflowTriggerType = "contact.subscribed"
	WorkflowTriggerManual            WorkflowTriggerType = "manual"
)

// WorkflowStepType enumerates supported automation steps.
type WorkflowStepType string

const (
	WorkflowStepSendEmail WorkflowStepType = "send_email"
	WorkflowStepWait      WorkflowStepType = "wait"
	WorkflowStepCondition WorkflowStepType = "condition"
)

// WorkflowStep is a single node in a workflow.
type WorkflowStep struct {
	ID        int              `json:"id"`
	StepType  WorkflowStepType `json:"stepType"`
	Position  int              `json:"position"`
	Config    map[string]any   `json:"config"`
	CreatedAt string           `json:"createdAt"`
}

// Workflow is an automation graph.
type Workflow struct {
	ID            int                 `json:"id"`
	PublicID      string              `json:"publicId"`
	Name          string              `json:"name"`
	TriggerType   WorkflowTriggerType `json:"triggerType"`
	TriggerConfig map[string]any      `json:"triggerConfig,omitempty"`
	Status        WorkflowStatus      `json:"status"`
	Steps         []WorkflowStep      `json:"steps,omitempty"`
	CreatedAt     string              `json:"createdAt"`
	UpdatedAt     string              `json:"updatedAt"`
}

// CreateWorkflowInput is the payload for POST /workflows.
type CreateWorkflowInput struct {
	Name          string              `json:"name"`
	TriggerType   WorkflowTriggerType `json:"trigger_type"`
	TriggerConfig map[string]any      `json:"trigger_config,omitempty"`
}

// AddWorkflowStepInput is the payload for POST /workflows/:id/steps.
type AddWorkflowStepInput struct {
	StepType WorkflowStepType `json:"step_type"`
	Config   map[string]any   `json:"config"`
	Position int              `json:"position"`
}

// UpdateWorkflowStepInput is the payload for PATCH /workflows/:id/steps/:sid.
type UpdateWorkflowStepInput struct {
	Config map[string]any `json:"config"`
}

// TriggerWorkflowInput is the payload for POST /workflows/:id/trigger.
type TriggerWorkflowInput struct {
	ContactID int `json:"contact_id"`
}

// WorkflowResponse wraps a single-workflow API result.
type WorkflowResponse struct {
	Workflow Workflow `json:"workflow"`
}

// WorkflowListResponse wraps the workflows-list API result.
type WorkflowListResponse struct {
	Data []Workflow `json:"data"`
}

// List returns all workflows.
func (r *WorkflowsResource) List(ctx context.Context) (*WorkflowListResponse, error) {
	out := &WorkflowListResponse{}
	if err := r.client.get(ctx, "/workflows", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create drafts a new workflow.
func (r *WorkflowsResource) Create(ctx context.Context, input *CreateWorkflowInput) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.post(ctx, "/workflows", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a workflow with its steps.
func (r *WorkflowsResource) Get(ctx context.Context, id string) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/workflows/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a workflow.
func (r *WorkflowsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/workflows/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddStep appends a step to a workflow.
func (r *WorkflowsResource) AddStep(ctx context.Context, id string, input *AddWorkflowStepInput) (*WorkflowStep, error) {
	out := &WorkflowStep{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/steps", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveStep deletes a workflow step.
func (r *WorkflowsResource) RemoveStep(ctx context.Context, id string, stepID int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/workflows/%s/steps/%d", url.PathEscape(id), stepID), out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateStep modifies the config of a workflow step.
func (r *WorkflowsResource) UpdateStep(ctx context.Context, id string, stepID int, input *UpdateWorkflowStepInput) (*WorkflowStep, error) {
	out := &WorkflowStep{}
	if err := r.client.patch(ctx, fmt.Sprintf("/workflows/%s/steps/%d", url.PathEscape(id), stepID), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Activate enables a workflow.
func (r *WorkflowsResource) Activate(ctx context.Context, id string) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/activate", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Pause disables a workflow without deleting it.
func (r *WorkflowsResource) Pause(ctx context.Context, id string) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/pause", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Trigger runs a manual-trigger workflow for a contact.
func (r *WorkflowsResource) Trigger(ctx context.Context, id string, input *TriggerWorkflowInput) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/trigger", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}
