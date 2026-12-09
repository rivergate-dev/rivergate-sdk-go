package rivergate

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CertificatePolicy struct {
	MaxValidityDays     int      `json:"max_validity_days"`
	AllowedDNS          []string `json:"allowed_dns"`
	AllowedIPCIDRs      []string `json:"allowed_ip_cidrs,omitempty"`
	AllowedEmailDomains []string `json:"allowed_email_domains,omitempty"`
	AllowIP             bool     `json:"allow_ip,omitempty"`
	AllowEmail          bool     `json:"allow_email,omitempty"`
	AllowedEKU          []string `json:"allowed_eku"`
	RequiredEKU         []string `json:"required_eku,omitempty"`
}

type CertificateAuthorityInput struct {
	Name         string            `json:"name"`
	CommonName   string            `json:"common_name"`
	ValidityDays int               `json:"validity_days"`
	PathLength   *int              `json:"path_length,omitempty"`
	Policy       CertificatePolicy `json:"policy"`
}

type CertificateAuthority struct {
	ID                  string            `json:"id"`
	OrganizationID      string            `json:"organization_id"`
	ProjectID           string            `json:"project_id"`
	ParentCAID          string            `json:"parent_ca_id,omitempty"`
	Name                string            `json:"name"`
	Type                string            `json:"type"`
	CertificatePEM      string            `json:"certificate_pem"`
	CertificateChainPEM string            `json:"certificate_chain_pem,omitempty"`
	PathLength          *int              `json:"path_length,omitempty"`
	Policy              CertificatePolicy `json:"policy"`
	Status              string            `json:"status"`
	CreatedAt           time.Time         `json:"created_at"`
}

type CertificateIssueInput struct {
	CSRPEM  string `json:"csr_pem"`
	Purpose string `json:"purpose"`
}

type ACMEAccountInput struct {
	DirectoryURL string `json:"directory_url"`
	ContactEmail string `json:"contact_email"`
	AgreeToTerms bool   `json:"agree_to_terms"`
}

type ACMEAccount struct {
	ID           string    `json:"id"`
	DirectoryURL string    `json:"directory_url"`
	AccountURL   string    `json:"account_url"`
	Contact      []string  `json:"contact"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type CloudflareDNSProviderInput struct {
	Name          string `json:"name"`
	EnvironmentID string `json:"environment_id"`
	SecretID      string `json:"secret_id"`
	ZoneID        string `json:"zone_id"`
	ZoneName      string `json:"zone_name"`
}

type DNSProvider struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	ZoneName  string    `json:"zone_name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Certificate struct {
	ID                      string         `json:"id"`
	OrganizationID          string         `json:"organization_id"`
	ProjectID               string         `json:"project_id"`
	CAID                    string         `json:"ca_id"`
	SerialNumber            string         `json:"serial_number"`
	CertificatePEM          string         `json:"certificate_pem"`
	CertificateChainPEM     string         `json:"certificate_chain_pem,omitempty"`
	Subject                 map[string]any `json:"subject"`
	DNSNames                []string       `json:"dns_names"`
	IPAddresses             []string       `json:"ip_addresses"`
	EmailAddresses          []string       `json:"email_addresses"`
	Purpose                 string         `json:"purpose"`
	OwnerPrincipalID        string         `json:"owner_principal_id"`
	Status                  string         `json:"status"`
	NotBefore               time.Time      `json:"not_before"`
	NotAfter                time.Time      `json:"not_after"`
	RevokedAt               *time.Time     `json:"revoked_at,omitempty"`
	RevocationReason        *int           `json:"revocation_reason,omitempty"`
	SupersedesCertificateID string         `json:"supersedes_certificate_id,omitempty"`
	Provenance              string         `json:"provenance"`
	ACMEAccountID           string         `json:"acme_account_id,omitempty"`
	CreatedAt               time.Time      `json:"created_at"`
}

func (c *Client) ListCertificateAuthorities(ctx context.Context, organization, project string) ([]CertificateAuthority, error) {
	var result []CertificateAuthority
	err := c.Do(ctx, http.MethodGet, horusProjectPath(organization, project)+"/certificate-authorities", nil, &result)
	return result, err
}

func (c *Client) CreateRootCertificateAuthority(ctx context.Context, organization, project string, input CertificateAuthorityInput) (CertificateAuthority, error) {
	var result CertificateAuthority
	err := c.Do(ctx, http.MethodPost, horusProjectPath(organization, project)+"/certificate-authorities", input, &result)
	return result, err
}

func (c *Client) CreateIntermediateCertificateAuthority(ctx context.Context, organization, project, parentCA string, input CertificateAuthorityInput) (CertificateAuthority, error) {
	var result CertificateAuthority
	path := horusProjectPath(organization, project) + "/certificate-authorities/" + url.PathEscape(parentCA) + "/intermediates"
	err := c.Do(ctx, http.MethodPost, path, input, &result)
	return result, err
}

func (c *Client) SetCertificateAuthorityStatus(ctx context.Context, organization, project, caID, status string) error {
	return c.Do(ctx, http.MethodPut, horusProjectPath(organization, project)+"/certificate-authorities/"+url.PathEscape(caID)+"/status", map[string]string{"status": status}, nil)
}

func (c *Client) DestroyCertificateAuthority(ctx context.Context, organization, project, caID string) error {
	return c.Do(ctx, http.MethodPost, horusProjectPath(organization, project)+"/certificate-authorities/"+url.PathEscape(caID)+"/destroy", nil, nil)
}

func (c *Client) ListCertificates(ctx context.Context, organization, project string) ([]Certificate, error) {
	var result []Certificate
	err := c.Do(ctx, http.MethodGet, horusProjectPath(organization, project)+"/certificates", nil, &result)
	return result, err
}

func (c *Client) GetCertificate(ctx context.Context, organization, project, certificateID string) (Certificate, error) {
	var result Certificate
	path := horusProjectPath(organization, project) + "/certificates/" + url.PathEscape(certificateID)
	err := c.Do(ctx, http.MethodGet, path, nil, &result)
	return result, err
}

func (c *Client) IssueCertificate(ctx context.Context, organization, project, caID string, input CertificateIssueInput) (Certificate, error) {
	var result Certificate
	path := horusProjectPath(organization, project) + "/certificate-authorities/" + url.PathEscape(caID) + "/certificates"
	err := c.Do(ctx, http.MethodPost, path, input, &result)
	return result, err
}

func (c *Client) RenewCertificate(ctx context.Context, organization, project, certificateID string, input CertificateIssueInput) (Certificate, error) {
	var result Certificate
	path := horusProjectPath(organization, project) + "/certificates/" + url.PathEscape(certificateID) + "/renew"
	err := c.Do(ctx, http.MethodPost, path, input, &result)
	return result, err
}

func (c *Client) RevokeCertificate(ctx context.Context, organization, project, certificateID string, reasonCode int) error {
	path := horusProjectPath(organization, project) + "/certificates/" + url.PathEscape(certificateID) + "/revoke"
	return c.Do(ctx, http.MethodPost, path, map[string]int{"reason_code": reasonCode}, nil)
}

func (c *Client) ListACMEAccounts(ctx context.Context, organization, project string) ([]ACMEAccount, error) {
	var result []ACMEAccount
	err := c.Do(ctx, http.MethodGet, horusProjectPath(organization, project)+"/acme/accounts", nil, &result)
	return result, err
}

func (c *Client) CreateACMEAccount(ctx context.Context, organization, project string, input ACMEAccountInput) (ACMEAccount, error) {
	var result ACMEAccount
	err := c.Do(ctx, http.MethodPost, horusProjectPath(organization, project)+"/acme/accounts", input, &result)
	return result, err
}

func (c *Client) ListDNSProviders(ctx context.Context, organization, project string) ([]DNSProvider, error) {
	var result []DNSProvider
	err := c.Do(ctx, http.MethodGet, horusProjectPath(organization, project)+"/dns-providers", nil, &result)
	return result, err
}

func (c *Client) ConfigureCloudflareDNS(ctx context.Context, organization, project string, input CloudflareDNSProviderInput) (DNSProvider, error) {
	var result DNSProvider
	err := c.Do(ctx, http.MethodPost, horusProjectPath(organization, project)+"/dns-providers/cloudflare", input, &result)
	return result, err
}

func (c *Client) IssueACMECertificate(ctx context.Context, organization, project, accountID, providerID string, input CertificateIssueInput) (Certificate, error) {
	var result Certificate
	path := horusProjectPath(organization, project) + "/acme/accounts/" + url.PathEscape(accountID) + "/dns-providers/" + url.PathEscape(providerID) + "/certificates"
	err := c.Do(ctx, http.MethodPost, path, input, &result)
	return result, err
}

func (c *Client) RenewACMECertificate(ctx context.Context, organization, project, accountID, providerID, certificateID string, input CertificateIssueInput) (Certificate, error) {
	var result Certificate
	path := horusProjectPath(organization, project) + "/acme/accounts/" + url.PathEscape(accountID) + "/dns-providers/" + url.PathEscape(providerID) + "/certificates/" + url.PathEscape(certificateID) + "/renew"
	err := c.Do(ctx, http.MethodPost, path, input, &result)
	return result, err
}

func horusProjectPath(organization, project string) string {
	return "/api/v1/organizations/" + url.PathEscape(strings.TrimSpace(organization)) + "/projects/" + url.PathEscape(strings.TrimSpace(project))
}
