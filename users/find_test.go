package users

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/oliver-binns/appstore-go/mocknetworking"
	"github.com/stretchr/testify/assert"
)

func TestFindByEmail_MakesRequest(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	_, _ = FindByEmail(httpClient, context.Background(), "https://example.com", "mail@oliverbinns.co.uk")

	assert.Equal(t, 2, len(httpClient.Requests))
	assert.Equal(t, "GET", httpClient.Requests[0].Method)
	assert.Equal(t, "https://example.com/v1/users?filter%5Busername%5D=mail%40oliverbinns.co.uk&limit=200&include=visibleApps&limit%5BvisibleApps%5D=50", httpClient.Requests[0].URL.String())
	assert.Equal(t, "GET", httpClient.Requests[1].Method)
	assert.Equal(t, "https://example.com/v1/userInvitations?filter%5Bemail%5D=mail%40oliverbinns.co.uk&limit=200&include=visibleApps&limit%5BvisibleApps%5D=50", httpClient.Requests[1].URL.String())
}

func TestFindByEmail_ReturnsErrorIfNon200Returned(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWithSingleResponse(http.StatusUnauthorized, `{}`)

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "mail@oliverbinns.co.uk")

	assert.Nil(t, user)
	assert.Equal(t, "unexpected status code: 401", err.Error())
}

func TestFindByEmail_ReturnsNilIfNotFound(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "notfound@example.com")

	assert.Nil(t, err)
	assert.Nil(t, user)
}

func TestFindByEmail_DecodesResponse(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWith200Response(`{
		"data": [
			{
				"type": "users",
				"id": "69a495c9-7dbc-5733-e053-5b8c7c1155b0",
				"attributes": {
					"allAppsVisible": true,
					"lastName": "Binns",
					"firstName": "Oliver",
					"provisioningAllowed": true,
					"roles": ["ACCOUNT_HOLDER", "ADMIN"],
					"username": "mail@oliverbinns.co.uk"
				},
				"relationships": {
					"visibleApps": {
						"data": [{"id": "123456", "type": "apps"}]
					}
				}
			}
		],
		"links": {}
	}`)

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "mail@oliverbinns.co.uk")

	assert.Nil(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "69a495c9-7dbc-5733-e053-5b8c7c1155b0", user.ID)
	assert.Equal(t, "Oliver", user.FirstName)
	assert.Equal(t, "Binns", user.LastName)
	assert.Equal(t, "mail@oliverbinns.co.uk", user.Username)
	assert.True(t, user.HasAcceptedInvite)
	assert.Equal(t, []string{"123456"}, user.VisibleAppIDs)
}

func TestFindByEmail_DecodesInvitationResponse(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{
				"data": [
					{
						"type": "userInvitations",
						"id": "69a495c9-7dbc-5733-e053-5b8c7c1155b0",
						"attributes": {
							"allAppsVisible": true,
							"lastName": "Binns",
							"firstName": "Oliver",
							"provisioningAllowed": true,
							"roles": ["ACCOUNT_HOLDER", "ADMIN"],
							"email": "mail@oliverbinns.co.uk"
						},
						"relationships": {
							"visibleApps": {
								"data": [{"id": "123456", "type": "apps"}]
							}
						}
					}
				],
				"links": {}
			}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "mail@oliverbinns.co.uk")

	assert.Nil(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "69a495c9-7dbc-5733-e053-5b8c7c1155b0", user.ID)
	assert.Equal(t, "Oliver", user.FirstName)
	assert.Equal(t, "Binns", user.LastName)
	assert.Equal(t, "mail@oliverbinns.co.uk", user.Username)
	assert.False(t, user.HasAcceptedInvite)
	assert.Equal(t, []string{"123456"}, user.VisibleAppIDs)
}

func TestFindByEmail_ReturnsAllVisibleAppsBeyondDefaultPageSize(t *testing.T) {
	var refs []string
	for i := 0; i < 12; i++ {
		refs = append(refs, fmt.Sprintf(`{"type":"apps","id":"app%d"}`, i))
	}
	httpClient := mocknetworking.MockHTTPClientWith200Response(`{
		"data": [{
			"type": "users",
			"id": "abcd",
			"attributes": {"username": "mail@oliverbinns.co.uk"},
			"relationships": {"visibleApps": {"data": [` + strings.Join(refs, ",") + `]}}
		}],
		"links": {}
	}`)

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "mail@oliverbinns.co.uk")

	assert.NoError(t, err)
	assert.Len(t, user.VisibleAppIDs, 12)
	assert.Contains(t, httpClient.Requests[0].URL.RawQuery, "limit%5BvisibleApps%5D=50")
}

func TestFindByEmail_IgnoresPartialUsernameMatches(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{
				"data": [
					{
						"type": "users",
						"id": "partial",
						"attributes": {"username": "dam@example.com"}
					},
					{
						"type": "users",
						"id": "exact",
						"attributes": {"username": "an@example.com"}
					}
				],
				"links": {}
			}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.NoError(t, err)
	if assert.NotNil(t, user) {
		assert.Equal(t, "exact", user.ID)
		assert.True(t, user.HasAcceptedInvite)
	}
}

func TestFindByEmail_ReturnsNilWhenUsernameOnlyPartiallyMatches(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{
				"data": [
					{
						"type": "users",
						"id": "partial",
						"attributes": {"username": "dam@example.com"}
					}
				],
				"links": {}
			}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.NoError(t, err)
	assert.Nil(t, user)
}

func TestFindByEmail_IgnoresPartialInvitationEmailMatches(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{
				"data": [
					{
						"type": "userInvitations",
						"id": "partial",
						"attributes": {"email": "dam@example.com"}
					},
					{
						"type": "userInvitations",
						"id": "exact",
						"attributes": {"email": "an@example.com"}
					}
				],
				"links": {}
			}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.NoError(t, err)
	if assert.NotNil(t, user) {
		assert.Equal(t, "exact", user.ID)
		assert.False(t, user.HasAcceptedInvite)
	}
}

func TestFindByEmail_ReturnsNilWhenInvitationEmailOnlyPartiallyMatches(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{
				"data": [
					{
						"type": "userInvitations",
						"id": "partial",
						"attributes": {"email": "dam@example.com"}
					}
				],
				"links": {}
			}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.NoError(t, err)
	assert.Nil(t, user)
}

func TestFindByEmail_MatchesEmailCaseInsensitively(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{
				"data": [
					{
						"type": "users",
						"id": "exact",
						"attributes": {"username": "An@Example.com"}
					}
				],
				"links": {}
			}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	user, err := FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.NoError(t, err)
	if assert.NotNil(t, user) {
		assert.Equal(t, "exact", user.ID)
	}
}

func TestFindByEmail_RequestsLargestUserPageSize(t *testing.T) {
	httpClient := &mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{Body: `{"data": [], "links": {}}`},
			{Body: `{"data": [], "links": {}}`},
		},
	}

	_, _ = FindByEmail(httpClient, context.Background(), "https://example.com", "an@example.com")

	assert.Len(t, httpClient.Requests, 2)
	assert.Contains(t, httpClient.Requests[0].URL.RawQuery, "limit=200")
	assert.Contains(t, httpClient.Requests[1].URL.RawQuery, "limit=200")
}
