package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// AgencyResource manages the client teams an agency team runs: creation,
// billing contacts, pay links, per-client price, invites and domain moves.
// Responses are returned as decoded JSON maps; see the API reference for
// their fields.
type AgencyResource struct {
	client *Client
}

// AgencyResult is a decoded JSON object.
type AgencyResult = map[string]any

// ListTeams returns the client teams: {"teams": [...]}.
func (r *AgencyResource) ListTeams(ctx context.Context) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.get(ctx, "/agency/teams", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateClientTeam creates a client team ({"name": …, …}).
func (r *AgencyResource) CreateClientTeam(ctx context.Context, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, "/agency/teams", input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListClients returns every client's billing status: {"clients": [...]}.
func (r *AgencyResource) ListClients(ctx context.Context) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.get(ctx, "/agency/clients", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetBillingStatus returns one client team's billing status.
func (r *AgencyResource) GetBillingStatus(ctx context.Context, teamID int) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.get(ctx, fmt.Sprintf("/agency/teams/%d/billing", teamID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetBillingContact sets a client team's billing contact.
func (r *AgencyResource) SetBillingContact(ctx context.Context, teamID int, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.put(ctx, fmt.Sprintf("/agency/teams/%d/billing-contact", teamID), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreatePayLink creates a pay link for a client team.
func (r *AgencyResource) CreatePayLink(ctx context.Context, teamID int, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/pay-links", teamID), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListPayLinks returns a client team's pay links.
func (r *AgencyResource) ListPayLinks(ctx context.Context, teamID int) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.get(ctx, fmt.Sprintf("/agency/teams/%d/pay-links", teamID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RevokePayLink revokes one pay link.
func (r *AgencyResource) RevokePayLink(ctx context.Context, teamID int, payLinkID string) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.delete(ctx, fmt.Sprintf("/agency/teams/%d/pay-links/%s", teamID, url.PathEscape(payLinkID)), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetClientPrice sets what the agency charges a client team.
func (r *AgencyResource) SetClientPrice(ctx context.Context, teamID int, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.put(ctx, fmt.Sprintf("/agency/teams/%d/price", teamID), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetPendingPayment gives a client team days of grace before payment.
func (r *AgencyResource) SetPendingPayment(ctx context.Context, teamID int, days int) (AgencyResult, error) {
	out := AgencyResult{}
	body := map[string]any{"days": days}
	if err := r.client.put(ctx, fmt.Sprintf("/agency/teams/%d/pending-payment", teamID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// InviteMember invites a member to a client team.
func (r *AgencyResource) InviteMember(ctx context.Context, teamID int, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/invites", teamID), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MoveDomain moves a domain between the agency and a client team.
func (r *AgencyResource) MoveDomain(ctx context.Context, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, "/agency/domain-moves", input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteTeam deletes an empty team (no domains, mailboxes, keys or payments).
func (r *AgencyResource) DeleteTeam(ctx context.Context, teamID int) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.delete(ctx, fmt.Sprintf("/agency/teams/%d", teamID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MovePlannedDomains moves a pay link's planned domains into its team; dryRun reports without moving.
func (r *AgencyResource) MovePlannedDomains(ctx context.Context, teamID int, payLinkID string, dryRun bool) (AgencyResult, error) {
	out := AgencyResult{}
	body := map[string]any{"dryRun": dryRun}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/pay-links/%s/move-domains", teamID, url.PathEscape(payLinkID)), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateClientTeamOf creates a client team managed by agencyTeamID.
func (r *AgencyResource) CreateClientTeamOf(ctx context.Context, agencyTeamID int, input map[string]any) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/clients", agencyTeamID), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AdoptClientTeam puts an existing team under agencyTeamID. Its owner must be
// signed in (a session or OAuth token, not an API key) and an admin of both teams.
func (r *AgencyResource) AdoptClientTeam(ctx context.Context, agencyTeamID int, teamID int) (AgencyResult, error) {
	out := AgencyResult{}
	body := map[string]any{"teamId": teamID}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/clients/adopt", agencyTeamID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ReleaseTeam ends the agency's management of teamID (its owner only).
func (r *AgencyResource) ReleaseTeam(ctx context.Context, teamID int) (AgencyResult, error) {
	out := AgencyResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/agency/teams/%d/release", teamID), map[string]any{}, &out); err != nil {
		return nil, err
	}
	return out, nil
}
