# Rivergate Go SDK

The `rivergate` package is the supported Go client for the versioned Rivergate REST API. It holds bearer tokens in memory only and supports typed organization, project, environment, and secret operations plus a generic request method.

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
