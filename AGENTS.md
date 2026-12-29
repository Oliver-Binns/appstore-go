# Agent instructions

## About this repository

A Go client for the [App Store Connect API](https://developer.apple.com/documentation/appstoreconnectapi). It is used by [terraform-provider-appstore](https://github.com/Oliver-Binns/terraform-provider-appstore).

- `client.go`: the public `Client`. Each method calls a function in a resource package.
- `users/`, `devices/`, `bundleids/`: one package per resource, with one file per operation, such as `get.go`.
- `authorization/` and `networking/`: sign and send requests.
- `openapi/`: Apple's API specification and the code generated from it. Do not edit `types.gen.go` by hand.
- `mocknetworking/`: a fake HTTP client for tests.

## Commands

```shell
go build ./...              # compile
go test ./...               # run all tests
golangci-lint run ./...     # run linter
go generate ./openapi/...   # update generated code
```

Run one test:

```shell
go test ./users/ -run TestGetUser_DecodesResponse -v
```

## Writing style

- Code should explain itself through clear names and small functions.
- Use comments to explain why code does something, or to flag unusual usage. Do not describe what the code does or write pseudocode for it.
- Keep code, documentation, commit messages and PR descriptions concise, and avoid jargon where possible.

## Code conventions

- **Adding an operation:** add its ID to `openapi/cfg.yaml`, and to `openapi/spec.json` if it is missing. Run `go generate ./openapi/...`, write the function in the resource package, then add a method to `Client`.
- **Operations:** write plain functions that take a `networking.HTTPClient` first, so they can be tested without a `Client`.
- **Missing resources:** wrap `networking.ErrNotFound` when a single resource returns a 404. `Find` functions return nil when nothing matches.
- **Sharing generated types:** use a type alias, such as `type UserRole = openapi.UserRole`, rather than a new type.
- **Optional values:** use the helpers in `internal/ptr`. `PtrOrNil` leaves out empty values, including `false`, so do not use it where an empty value must be sent.

## App Store Connect behaviour

- Invited users are stored separately until they accept. `users.Get` checks invitations when it cannot find a user, and sets `HasAcceptedInvite` to `false`.
- Searching by bundle ID also returns longer matches, so `FindByIdentifier` picks out the exact one.

## Testing

Write a failing test before a fix or feature. Tests use `mocknetworking.MockHTTPClient`, which returns its responses in order. Compare JSON with `assert.JSONEq`, as the order of fields can change.

## Pull requests

- Where possible, split changes into small PRs that build on each other. Aim for under 300 changed lines each, with a maximum of 500.
- When reviewing, if a problem already exists on `main`, fix it in a separate PR rather than the current one.
- PR titles must follow [Conventional Commits](https://www.conventionalcommits.org/), as they decide the next release version.
- Keep commit messages to one summary line in the same format, unless important context would be lost.
- Update this file when conventions or structure change.
