package poststack

// attachResources wires each resource struct to the parent client. Called
// once from NewClient.
func (c *Client) attachResources() {
	c.Emails = &EmailsResource{client: c}
	c.Domains = &DomainsResource{client: c}
	c.Contacts = &ContactsResource{client: c}
	c.ContactProperties = &ContactPropertiesResource{client: c}
	c.Segments = &SegmentsResource{client: c}
	c.Templates = &TemplatesResource{client: c}
	c.Webhooks = &WebhooksResource{client: c}
	c.Broadcasts = &BroadcastsResource{client: c}
	c.Suppressions = &SuppressionsResource{client: c}
	c.APIKeys = &APIKeysResource{client: c}
	c.Mailboxes = &MailboxesResource{client: c}
	c.InboundEmails = &InboundEmailsResource{client: c}
	c.SubscriptionTopics = &SubscriptionTopicsResource{client: c}
	c.Workflows = &WorkflowsResource{client: c}
	c.SignupForms = &SignupFormsResource{client: c}
	c.EmailValidations = &EmailValidationsResource{client: c}
	c.NotificationChannels = &NotificationChannelsResource{client: c}
}
