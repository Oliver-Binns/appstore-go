# App Store Connect Go Client

This repository is a [Go](https://go.dev) client for the [App Store Connect API](https://developer.apple.com/documentation/appstoreconnectapi). It is used by the [App Store Connect Terraform provider](https://github.com/Oliver-Binns/terraform-provider-appstore).

This project is still a work-in-progress. It currently supports users, devices and bundle IDs.

## Usage

```shell
go get github.com/oliver-binns/appstore-go
```

Create an API key in the [Users and Access](https://appstoreconnect.apple.com/access/api) section of App Store Connect, then pass its details to the client:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/oliver-binns/appstore-go"
)

func main() {
	privateKey, err := os.ReadFile("private_api_key.p8")
	if err != nil {
		log.Fatal(err)
	}

	client := appstore.AppStoreClient("KEY_ID", "ISSUER_ID", string(privateKey))

	user, err := client.FindUserByEmail(context.Background(), "user@example.com")
	if err != nil {
		log.Fatal(err)
	}
	if user == nil {
		log.Fatal("user not found")
	}
	fmt.Println(user.FirstName, user.LastName)
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Pull request titles must follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), as they decide the next release version.

### Requirements

- [Go](https://golang.org/doc/install), using the version in [`go.mod`](go.mod) or later
- [golangci-lint](https://golangci-lint.run)

### Developing the client

```shell
go build ./...              # compile
go test ./...               # run tests
golangci-lint run ./...     # run linter
go generate ./openapi/...   # update generated code
```
