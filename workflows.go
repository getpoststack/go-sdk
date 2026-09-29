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
	// WorkflowTriggerCustom starts on an application event posted with
	// Workflows.PostEvent whose name matches trigger_config.eventName.
	WorkflowTriggerCustom WorkflowTriggerType = "custom"
)

// Workflow is an automation graph.
type Workflow struct {
	ID            int                 `json:"id"`
	PublicID      string              `json:"publicId"`
	Name          string              `json:"name"`
	TriggerType   WorkflowTriggerType `json:"triggerType"`
	TriggerConfig map[string]any      `json:"triggerConfig,omitempty"`
	Status        WorkflowStatus      `json:"status"`
	CreatedAt     string              `json:"createdAt"`
	UpdatedAt     string              `json:"updatedAt"`
}

// ── Graph (v2 visual builder) ──────────────────────────────────
//
// Workflows are authored as a graph of nodes + edges. The old step-based
// endpoints (/workflows/:id/steps) were removed server-side by migration 0102;
// use GetGraph/PutGraph/ValidateGraph instead.

// WorkflowNodeType enumerates the kinds of nodes a graph can contain.
type WorkflowNodeType string

const (
	WorkflowNodeTrigger   WorkflowNodeType = "trigger"
	WorkflowNodeSendEmail WorkflowNodeType = "send_email"
	WorkflowNodeWait      WorkflowNodeType = "wait"
	WorkflowNodeCondition WorkflowNodeType = "condition"
	WorkflowNodeWebhook   WorkflowNodeType = "webhook"
)

// WorkflowEdgeBranch labels a conditional edge ("match"/"no_match"); nil for
// unconditional edges.
type WorkflowEdgeBranch string

const (
	WorkflowEdgeMatch   WorkflowEdgeBranch = "match"
	WorkflowEdgeNoMatch WorkflowEdgeBranch = "no_match"
)

// WorkflowNode is a single node on the canvas, keyed by PublicID.
type WorkflowNode struct {
	PublicID string           `json:"public_id"`
	Type     WorkflowNodeType `json:"type"`
	Config   map[string]any   `json:"config"`
	CanvasX  int              `json:"canvas_x"`
	CanvasY  int              `json:"canvas_y"`
}

// WorkflowEdge connects two nodes by their public ids.
type WorkflowEdge struct {
	FromPublicID string              `json:"from_public_id"`
	ToPublicID   string              `json:"to_public_id"`
	Branch       *WorkflowEdgeBranch `json:"branch"`
}

// WorkflowGraph is a workflow's nodes + edges.
type WorkflowGraph struct {
	Nodes []WorkflowNode `json:"nodes"`
	Edges []WorkflowEdge `json:"edges"`
}

// PutWorkflowGraphInput is the payload for PUT /workflows/:id/graph.
type PutWorkflowGraphInput struct {
	Nodes []WorkflowNode `json:"nodes"`
	Edges []WorkflowEdge `json:"edges"`
}

// WorkflowGraphResponse wraps a graph result ({ "graph": {...} }).
type WorkflowGraphResponse struct {
	Graph WorkflowGraph `json:"graph"`
}

// WorkflowGraphValidation is the result of POST /workflows/:id/validate.
type WorkflowGraphValidation struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// CreateWorkflowInput is the payload for POST /workflows.
type CreateWorkflowInput struct {
	Name          string              `json:"name"`
	TriggerType   WorkflowTriggerType `json:"trigger_type"`
	TriggerConfig map[string]any      `json:"trigger_config,omitempty"`
}

// UpdateWorkflowInput is the payload for PATCH /workflows/:id.
type UpdateWorkflowInput struct {
	Name          string              `json:"name,omitempty"`
	TriggerType   WorkflowTriggerType `json:"trigger_type,omitempty"`
	TriggerConfig map[string]any      `json:"trigger_config,omitempty"`
	// ClearTriggerConfig sends trigger_config: null.
	ClearTriggerConfig bool `json:"-"`
}

// MarshalJSON sends trigger_config: null when ClearTriggerConfig is set.
func (in UpdateWorkflowInput) MarshalJSON() ([]byte, error) {
	type plain UpdateWorkflowInput
	return marshalWithNulls(plain(in), map[string]bool{"trigger_config": in.ClearTriggerConfig})
}

// TriggerWorkflowInput is the payload for POST /workflows/:id/trigger.
type TriggerWorkflowInput struct {
	// ContactID is the contact publicId (e.g. "con_..."), resolved team-scoped
	// server-side.
	ContactID string `json:"contact_id"`
}

// WorkflowRun is one contact's enrolment in a workflow.
type WorkflowRun struct {
	ID            int     `json:"id"`
	WorkflowID    int     `json:"workflowId"`
	ContactID     int     `json:"contactId"`
	Status        string  `json:"status"` // running | completed | failed | …
	CurrentNodeID *int    `json:"currentNodeId"`
	NodesVisited  int     `json:"nodesVisited"`
	StartedAt     string  `json:"startedAt"`
	CompletedAt   *string `json:"completedAt"`
}

// TriggerWorkflowResult is the result of Workflows.Trigger: the run it
// started.
type TriggerWorkflowResult struct {
	Run WorkflowRun `json:"run"`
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

// Get fetches a workflow.
func (r *WorkflowsResource) Get(ctx context.Context, id string) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/workflows/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a workflow's name and/or trigger config.
func (r *WorkflowsResource) Update(ctx context.Context, id string, input *UpdateWorkflowInput) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.patch(ctx, fmt.Sprintf("/workflows/%s", url.PathEscape(id)), input, out); err != nil {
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

// GetGraph fetches a workflow's graph (nodes + edges) for the visual builder.
func (r *WorkflowsResource) GetGraph(ctx context.Context, id string) (*WorkflowGraphResponse, error) {
	out := &WorkflowGraphResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/workflows/%s/graph", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// PutGraph atomically replaces a workflow's graph.
func (r *WorkflowsResource) PutGraph(ctx context.Context, id string, input *PutWorkflowGraphInput) (*WorkflowGraphResponse, error) {
	out := &WorkflowGraphResponse{}
	if err := r.client.put(ctx, fmt.Sprintf("/workflows/%s/graph", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateGraph validates a workflow's stored graph without saving.
func (r *WorkflowsResource) ValidateGraph(ctx context.Context, id string) (*WorkflowGraphValidation, error) {
	out := &WorkflowGraphValidation{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/validate", url.PathEscape(id)), nil, out); err != nil {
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

// Trigger starts a run of a manual-trigger workflow for a contact and
// returns it. The workflow must be active and its trigger type manual,
// otherwise the API answers 422.
func (r *WorkflowsResource) Trigger(ctx context.Context, id string, input *TriggerWorkflowInput) (*TriggerWorkflowResult, error) {
	out := &TriggerWorkflowResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/trigger", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkflowEventInput is the payload for POST /workflows/events. Identify
// the contact by ContactID (a "con_…" publicId) or Email; one is required.
type WorkflowEventInput struct {
	// Event is your own event name, matched EXACTLY (case-sensitive) against
	// each custom-trigger workflow's event name.
	Event     string `json:"event"`
	ContactID string `json:"contact_id,omitempty"`
	Email     string `json:"email,omitempty"`
}

// WorkflowEventResult is the result of PostEvent. Matched is the number of
// workflows the event started a run in.
type WorkflowEventResult struct {
	Event   string `json:"event"`
	Matched int    `json:"matched"`
}

// PostEvent records an application-defined event and enrols the contact in
// every ACTIVE workflow whose custom trigger names that event. Check
// Matched: a misspelled event name is accepted and enrols nobody.
func (r *WorkflowsResource) PostEvent(ctx context.Context, input *WorkflowEventInput) (*WorkflowEventResult, error) {
	out := &WorkflowEventResult{}
	if err := r.client.post(ctx, "/workflows/events", input, out); err != nil {
		return nil, err
	}
	return out, nil
}
