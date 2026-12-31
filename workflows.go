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
	// HasWebhookSigningSecret is set on Get: whether signed webhook steps can sign.
	HasWebhookSigningSecret *bool `json:"hasWebhookSigningSecret,omitempty"`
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
	// WorkflowNodeWaitForEvent parks a run until a custom event, or a human
	// open/click of an earlier email, arrives ("match") or times out ("no_match").
	WorkflowNodeWaitForEvent      WorkflowNodeType = "wait_for_event"
	WorkflowNodeUpdateContact     WorkflowNodeType = "update_contact"
	WorkflowNodeSegmentMembership WorkflowNodeType = "segment_membership"
	WorkflowNodeTopicSubscription WorkflowNodeType = "topic_subscription"
	WorkflowNodeNotify            WorkflowNodeType = "notify"
	// WorkflowNodeSplitTest sends each run down branch "a" or "b", by percentage.
	WorkflowNodeSplitTest WorkflowNodeType = "split_test"
	// WorkflowNodeStartWorkflow starts another workflow of the same brand.
	WorkflowNodeStartWorkflow WorkflowNodeType = "start_workflow"
)

// WorkflowEdgeBranch labels an edge out of a branching node ("match"/"no_match",
// or "a"/"b" for a split test); nil for unconditional edges.
type WorkflowEdgeBranch string

const (
	WorkflowEdgeMatch   WorkflowEdgeBranch = "match"
	WorkflowEdgeNoMatch WorkflowEdgeBranch = "no_match"
	WorkflowEdgeA       WorkflowEdgeBranch = "a"
	WorkflowEdgeB       WorkflowEdgeBranch = "b"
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

// WorkflowRecipe is a ready-made workflow CreateFromRecipe can build.
type WorkflowRecipe struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	TriggerType   string         `json:"trigger_type"`
	TriggerConfig map[string]any `json:"trigger_config"`
	// Steps after the trigger; EmailSteps each need a template before activation.
	Steps      int      `json:"steps"`
	EmailSteps int      `json:"email_steps"`
	Setup      []string `json:"setup"`
	Nodes      []struct {
		Key    string         `json:"key"`
		Type   string         `json:"type"`
		Config map[string]any `json:"config"`
	} `json:"nodes"`
	Edges []struct {
		From   string  `json:"from"`
		To     string  `json:"to"`
		Branch *string `json:"branch"`
	} `json:"edges"`
}

// WorkflowRecipeListResponse is the response of ListRecipes.
type WorkflowRecipeListResponse struct {
	Data []WorkflowRecipe `json:"data"`
}

// CreateWorkflowFromRecipeInput names the recipe (welcome_series,
// re_engagement, birthday, abandoned_cart, post_purchase).
type CreateWorkflowFromRecipeInput struct {
	Recipe  string `json:"recipe"`
	Name    string `json:"name,omitempty"`
	BrandID string `json:"brand_id,omitempty"`
}

// ListRecipes lists the ready-made workflows.
func (r *WorkflowsResource) ListRecipes(ctx context.Context) (*WorkflowRecipeListResponse, error) {
	out := &WorkflowRecipeListResponse{}
	if err := r.client.get(ctx, "/workflows/recipes", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateFromRecipe creates a draft workflow from a recipe. Its email steps
// have no template yet, so it cannot be activated until each has one.
func (r *WorkflowsResource) CreateFromRecipe(ctx context.Context, input *CreateWorkflowFromRecipeInput) (*WorkflowResponse, error) {
	out := &WorkflowResponse{}
	if err := r.client.post(ctx, "/workflows/from-recipe", input, out); err != nil {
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

// WorkflowWebhookSecret is the plaintext signing secret, returned only once.
type WorkflowWebhookSecret struct {
	SigningSecret string `json:"signingSecret"`
}

// RotateWebhookSecret generates (or replaces) the secret the workflow's
// webhook steps with "sign": true sign with. Verify X-PostStack-Signature
// with client.Webhooks.Verify, exactly like an outbound webhook.
func (r *WorkflowsResource) RotateWebhookSecret(ctx context.Context, id string) (*WorkflowWebhookSecret, error) {
	out := &WorkflowWebhookSecret{}
	if err := r.client.post(ctx, fmt.Sprintf("/workflows/%s/webhook-secret", url.PathEscape(id)), nil, out); err != nil {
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
	// BrandID says which brand's contact Email means: a "brd_…" id, or
	// "none" for the team's own contacts. Omitted, the address must be a
	// contact of exactly one brand (the API answers 409 otherwise).
	BrandID string `json:"brand_id,omitempty"`
	// Data is the event's own data (an order, a cart…), at most 16 KB as
	// JSON. Each run it starts keeps it: {{event.order_id}} in the run's
	// emails, event.order_id as a condition field.
	Data map[string]any `json:"data,omitempty"`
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

// WorkflowNodeStats holds one node's numbers from Workflows.GetStats.
type WorkflowNodeStats struct {
	NodeID string `json:"node_id"`
	Type   string `json:"type"`
	// Entered counts runs that reached this node.
	Entered int `json:"entered"`
	// Active counts runs parked here now (waiting, or held while paused).
	Active    int `json:"active"`
	Completed int `json:"completed"`
	// Exited counts runs that left the journey at this node.
	Exited int `json:"exited"`
	// Failed counts runs that failed or were stopped at this node.
	Failed    int `json:"failed"`
	Sends     int `json:"sends"`
	Delivered int `json:"delivered"`
	// Opens and Clicks are unique and human only (prefetches/scanners excluded).
	Opens        int `json:"opens"`
	Clicks       int `json:"clicks"`
	Unsubscribes int `json:"unsubscribes"`
}

// WorkflowRunTotals counts a workflow's runs by outcome.
type WorkflowRunTotals struct {
	Total     int `json:"total"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Exited    int `json:"exited"`
	Failed    int `json:"failed"`
}

// WorkflowStats is the result of Workflows.GetStats.
type WorkflowStats struct {
	WorkflowID string              `json:"workflow_id"`
	Runs       WorkflowRunTotals   `json:"runs"`
	Nodes      []WorkflowNodeStats `json:"nodes"`
}

// GetStats returns per-node stats for a workflow.
func (r *WorkflowsResource) GetStats(ctx context.Context, id string) (*WorkflowStats, error) {
	out := &WorkflowStats{}
	if err := r.client.get(ctx, fmt.Sprintf("/workflows/%s/stats", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkflowRunContact identifies the contact of a run.
type WorkflowRunContact struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// WorkflowRunSummary is one run as Workflows.ListRuns returns it.
type WorkflowRunSummary struct {
	ID int `json:"id"`
	// Status is running | completed | exited | failed | stopped.
	Status string `json:"status"`
	// ExitReason is set when Status is exited.
	ExitReason    *string            `json:"exit_reason"`
	Contact       WorkflowRunContact `json:"contact"`
	CurrentNodeID *string            `json:"current_node_id"`
	StartedAt     string             `json:"started_at"`
	CompletedAt   *string            `json:"completed_at"`
}

// ListWorkflowRunsParams pages and filters Workflows.ListRuns. May be nil.
type ListWorkflowRunsParams struct {
	Page    *int
	PerPage *int
	// Status keeps only runs with this status.
	Status string
}

func (p *ListWorkflowRunsParams) values() url.Values {
	if p == nil {
		return url.Values{}
	}
	v := listParamsValues(&ListParams{Page: p.Page, PerPage: p.PerPage})
	if p.Status != "" {
		v.Set("status", p.Status)
	}
	return v
}

// WorkflowRunListResponse is the result of Workflows.ListRuns.
type WorkflowRunListResponse struct {
	Data []WorkflowRunSummary `json:"data"`
	Meta PaginationMeta       `json:"meta"`
}

// ListRuns returns a workflow's runs, newest first.
func (r *WorkflowsResource) ListRuns(ctx context.Context, id string, params *ListWorkflowRunsParams) (*WorkflowRunListResponse, error) {
	out := &WorkflowRunListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/workflows/%s/runs", url.PathEscape(id)), params.values(), out); err != nil {
		return nil, err
	}
	return out, nil
}
