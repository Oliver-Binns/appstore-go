package users

import (
	"context"
	"io"
	"testing"

	"github.com/oliver-binns/appstore-go/mocknetworking"
	"github.com/stretchr/testify/assert"
)

func TestModifyUser_MakesRequest(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWith200Response(`{"data":{"type":"users","id":"abcd1234-5678-90ab-cdef-1234567890ab","attributes":{}}}`)

	_, _ = Modify(
		httpClient, context.Background(), "https://example.com", "abcd1234-5678-90ab-cdef-1234567890ab",
		User{
			AllAppsVisible:      true,
			ProvisioningAllowed: true,
		},
	)

	assert.Equal(t, len(httpClient.Requests), 1)
	assert.Equal(t, httpClient.Requests[0].Method, "PATCH")
	assert.Equal(t, httpClient.Requests[0].Header.Get("Content-Type"), "application/json")
	assert.Equal(t, httpClient.Requests[0].URL.String(), "https://example.com/v1/users/abcd1234-5678-90ab-cdef-1234567890ab")

	bodyBytes, err := io.ReadAll(httpClient.Requests[0].Body)
	assert.NoError(t, err)
	bodyString := string(bodyBytes)
	assert.JSONEq(t, `{"data":{"id":"abcd1234-5678-90ab-cdef-1234567890ab","type":"users","attributes":{"allAppsVisible":true,"provisioningAllowed":true}}}`, bodyString)
}

func TestModifyUser_SendsFalseValues(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWith200Response(`{"data":{"type":"users","id":"abcd1234-5678-90ab-cdef-1234567890ab","attributes":{}}}`)

	_, _ = Modify(
		httpClient, context.Background(), "https://example.com", "abcd1234-5678-90ab-cdef-1234567890ab",
		User{
			AllAppsVisible:      false,
			ProvisioningAllowed: false,
			VisibleAppIDs:       []string{"123456"},
		},
	)

	assert.Equal(t, len(httpClient.Requests), 1)

	bodyBytes, err := io.ReadAll(httpClient.Requests[0].Body)
	assert.NoError(t, err)
	bodyString := string(bodyBytes)
	assert.JSONEq(t, `{"data":{"id":"abcd1234-5678-90ab-cdef-1234567890ab","type":"users","attributes":{"allAppsVisible":false,"provisioningAllowed":false},"relationships":{"visibleApps":{"data":[{"type":"apps","id":"123456"}]}}}}`, bodyString)
}

func TestModifyUser_ReturnsErrorForEmptyID(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWith200Response(`{}`)

	user, err := Modify(
		httpClient, context.Background(), "https://example.com", "",
		User{},
	)

	assert.Nil(t, user)
	assert.ErrorContains(t, err, "user ID cannot be empty")
	assert.Equal(t, 0, len(httpClient.Requests))
}

func TestModifyUser_ReturnsErrorForNon200Response(t *testing.T) {
	forbidden := 403
	httpClient := mocknetworking.MockHTTPClient{
		Responses: []mocknetworking.MockHTTPResponse{
			{
				StatusCode: &forbidden,
				Body:       `{"errors": [{"status": "403", "title": "Forbidden"}]}`,
			},
		},
	}

	user, err := Modify(
		&httpClient, context.Background(), "https://example.com", "dummy-id",
		User{},
	)

	assert.Nil(t, user)
	assert.ErrorContains(t, err, "403")
}

func TestModifyUser_DecodesResponse(t *testing.T) {
	httpClient := mocknetworking.MockHTTPClientWith200Response(`
	{
		"data": {
			"type": "users",
			"id": "69a495c9-7dbc-5733-e053-5b8c7c1155b0",
			"attributes": {
				"allAppsVisible": true,
				"lastName": "Binns",
				"firstName": "Oliver",
				"provisioningAllowed": true,
				"roles": ["ACCOUNT_HOLDER", "ADMIN"],
				"username": "mail@oliverbinns.co.uk"
			}
		}
	}`)

	user, _ := Modify(
		httpClient, context.Background(), "https://example.com", "dummy-id",
		User{
			AllAppsVisible:      false,
			ProvisioningAllowed: false,
			VisibleAppIDs:       []string{"123456", "567890"},
		},
	)

	assert.Equal(t, "Oliver", user.FirstName)
	assert.Equal(t, "Binns", user.LastName)
	assert.Equal(t, "mail@oliverbinns.co.uk", user.Username)
	assert.True(t, user.ProvisioningAllowed)
	assert.True(t, user.AllAppsVisible)

	// Visible App IDs are returned from the input as these are not available in the API response:
	assert.Equal(t, []string{"123456", "567890"}, user.VisibleAppIDs)
}
