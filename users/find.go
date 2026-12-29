package users

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/oliver-binns/appstore-go/internal/ptr"
	"github.com/oliver-binns/appstore-go/networking"
	"github.com/oliver-binns/appstore-go/openapi"
)

// maxVisibleApps is the largest page size the API allows for included visibleApps.
const maxVisibleApps = 50

// maxPageSize is the largest page size App Store Connect accepts for collection requests.
const maxPageSize = 200

func FindByEmail(c networking.HTTPClient, ctx context.Context, rawURL string, email string) (*User, error) {
	user, err := findActiveUserByEmail(c, ctx, rawURL, email)
	if err != nil || user != nil {
		return user, err
	}
	return findInvitationByEmail(c, ctx, rawURL, email)
}

func findActiveUserByEmail(c networking.HTTPClient, ctx context.Context, rawURL string, email string) (*User, error) {
	client, err := openapi.NewClientWithResponses(rawURL, openapi.WithHTTPClient(c))
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// The username filter also matches partial values, so request the largest
	// page and pick the exact match.
	filters := []string{email}
	include := []openapi.UsersGetCollectionParamsInclude{openapi.UsersGetCollectionParamsIncludeVisibleApps}
	limit := maxPageSize
	resp, err := client.UsersGetCollectionWithResponse(ctx, &openapi.UsersGetCollectionParams{
		FilterUsername:   &filters,
		Include:          &include,
		Limit:            &limit,
		LimitVisibleApps: ptr.PtrOrNil(maxVisibleApps),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode())
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("failed to decode response")
	}

	var match *openapi.User
	for i := range resp.JSON200.Data {
		attrs := resp.JSON200.Data[i].Attributes
		if attrs != nil && attrs.Username != nil && strings.EqualFold(*attrs.Username, email) {
			match = &resp.JSON200.Data[i]
			break
		}
	}
	if match == nil {
		return nil, nil
	}

	return &User{
		ID:                  match.Id,
		FirstName:           ptr.Deref(match.Attributes.FirstName),
		LastName:            ptr.Deref(match.Attributes.LastName),
		Username:            ptr.Deref(match.Attributes.Username),
		Roles:               ptr.Deref(match.Attributes.Roles),
		AllAppsVisible:      ptr.Deref(match.Attributes.AllAppsVisible),
		ProvisioningAllowed: ptr.Deref(match.Attributes.ProvisioningAllowed),
		HasAcceptedInvite:   true,
		VisibleAppIDs:       visibleAppIDs(match.Relationships),
	}, nil
}

func findInvitationByEmail(c networking.HTTPClient, ctx context.Context, rawURL string, email string) (*User, error) {
	client, err := openapi.NewClientWithResponses(rawURL, openapi.WithHTTPClient(c))
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// The email filter also matches partial values, so request the largest
	// page and pick the exact match.
	filters := []string{email}
	include := []openapi.UserInvitationsGetCollectionParamsInclude{openapi.UserInvitationsGetCollectionParamsIncludeVisibleApps}
	limit := maxPageSize
	resp, err := client.UserInvitationsGetCollectionWithResponse(ctx, &openapi.UserInvitationsGetCollectionParams{
		FilterEmail:      &filters,
		Include:          &include,
		Limit:            &limit,
		LimitVisibleApps: ptr.PtrOrNil(maxVisibleApps),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find invitation by email: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode())
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("failed to decode response")
	}

	var match *openapi.UserInvitation
	for i := range resp.JSON200.Data {
		attrs := resp.JSON200.Data[i].Attributes
		if attrs != nil && attrs.Email != nil && strings.EqualFold(string(*attrs.Email), email) {
			match = &resp.JSON200.Data[i]
			break
		}
	}
	if match == nil {
		return nil, nil
	}

	return &User{
		ID:                  match.Id,
		FirstName:           ptr.Deref(match.Attributes.FirstName),
		LastName:            ptr.Deref(match.Attributes.LastName),
		Username:            string(ptr.Deref(match.Attributes.Email)),
		Roles:               ptr.Deref(match.Attributes.Roles),
		AllAppsVisible:      ptr.Deref(match.Attributes.AllAppsVisible),
		ProvisioningAllowed: ptr.Deref(match.Attributes.ProvisioningAllowed),
		HasAcceptedInvite:   false,
		VisibleAppIDs:       visibleAppIDs(match.Relationships),
	}, nil
}
