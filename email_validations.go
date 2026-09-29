package poststack

import "context"

// EmailValidationsResource exposes /email-validations endpoints.
type EmailValidationsResource struct {
	client *Client
}

// EmailValidationResult is the top-level verdict on a validated address.
type EmailValidationResult string

const (
	EmailValidationDeliverable   EmailValidationResult = "deliverable"
	EmailValidationUndeliverable EmailValidationResult = "undeliverable"
	EmailValidationRisky         EmailValidationResult = "risky"
	EmailValidationUnknown       EmailValidationResult = "unknown"
)

// EmailValidationRisk is the risk rating of a validated address.
type EmailValidationRisk string

const (
	EmailValidationRiskLow    EmailValidationRisk = "low"
	EmailValidationRiskMedium EmailValidationRisk = "medium"
	EmailValidationRiskHigh   EmailValidationRisk = "high"
)

// EmailValidationChecks are the individual checks behind a verdict.
type EmailValidationChecks struct {
	Syntax     bool `json:"syntax"`
	MX         bool `json:"mx"`
	Disposable bool `json:"disposable"`
	Role       bool `json:"role"`
	Free       bool `json:"free"`
}

// EmailValidation is the validation result for a single address.
type EmailValidation struct {
	Email  string                `json:"email"`
	Result EmailValidationResult `json:"result"`
	Checks EmailValidationChecks `json:"checks"`
	Risk   EmailValidationRisk   `json:"risk"`
}

// EmailValidationBatchResponse wraps batch validation results.
type EmailValidationBatchResponse struct {
	Results []EmailValidation `json:"results"`
}

// Validate checks a single email address.
func (r *EmailValidationsResource) Validate(ctx context.Context, email string) (*EmailValidation, error) {
	body := map[string]string{"email": email}
	out := &EmailValidation{}
	if err := r.client.post(ctx, "/email-validations", body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateBatch checks multiple addresses in a single request.
func (r *EmailValidationsResource) ValidateBatch(ctx context.Context, emails []string) (*EmailValidationBatchResponse, error) {
	body := map[string][]string{"emails": emails}
	out := &EmailValidationBatchResponse{}
	if err := r.client.post(ctx, "/email-validations/batch", body, out); err != nil {
		return nil, err
	}
	return out, nil
}
