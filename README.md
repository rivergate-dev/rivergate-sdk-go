# Rivergate Go SDK

The `rivergate` package is the supported Go client for the versioned Rivergate REST API. It holds bearer tokens in memory only and supports typed organization, project, environment, ANUBIS Secrets Management & KMS, and HORUS certificate lifecycle operations plus a generic request method.

```go
import (
	"context"
	rivergate "github.com/rivergate-dev/rivergate-sdk-go"
)

client, err := rivergate.NewClient("https://rivergate.example.com", token)
if err != nil {
	return err
}

organizations, err := client.ListOrganizations(context.Background())
if err != nil {
	return err
}
_ = organizations
```

Use HTTPS for deployed instances. Plain HTTP is accepted only for loopback addresses. Secret values returned by explicit value reads are plaintext in process memory; do not log or persist them. The API contract and full behavior guide are in the core [`rivergate` repository](../rivergate/docs/api/developer-guide.md).

KMS helpers cover key listing/creation, rotation, enablement, disablement, destruction, encrypt/decrypt, and data-key generation/unwrap. `DecryptKMS`, `GenerateKMSDataKey`, and `DecryptKMSDataKey` return plaintext bytes; clear those buffers when practical and never log them. Destroying a key is irreversible and requires disabling it first.

HORUS — PKI & Certificate Management helpers cover root/intermediate authority creation, authority status and destruction, certificate list/get/issue/renew/revoke, ACME account setup, Cloudflare DNS provider configuration, and ACME issue/renew. Certificate signing uses ANUBIS-protected CA key operations; CSRs contain public-key material, and callers retain the corresponding leaf private key. Platform recovery endpoints use the dashboard's human administrator session and CSRF protection and are not exposed by this SDK. OSIRIS organization observability is available through the REST API with the caller's organization authorization.
