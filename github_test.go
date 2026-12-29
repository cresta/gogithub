package gogithub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shurcooL/githubv4"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGithubGraphQLAPI_CreatePullRequest(t *testing.T) {
	for _, tc := range []struct {
		name  string
		draft bool
	}{
		{name: "ready for review"},
		{name: "draft", draft: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, result := range []struct {
				name     string
				response string
				wantErr  bool
			}{
				{name: "success", response: `{"data":{"createPullRequest":{"pullRequest":{"number":42}}}}`},
				{name: "API error", response: `{"errors":[{"message":"head branch not found"}]}`, wantErr: true},
			} {
				t.Run(result.name, func(t *testing.T) {
					var requests int
					httpClient := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
						requests++
						require.Equal(t, http.MethodPost, req.Method)
						var request struct {
							Query     string
							Variables struct {
								Input map[string]interface{}
							}
						}
						require.NoError(t, json.NewDecoder(req.Body).Decode(&request))
						require.Contains(t, request.Query, "createPullRequest(")
						require.Equal(t, map[string]interface{}{
							"repositoryId": "repository-id",
							"baseRefName":  "main",
							"headRefName":  "feature-branch",
							"title":        "PR title",
							"body":         "PR body",
							"draft":        tc.draft,
						}, request.Variables.Input)
						return &http.Response{
							StatusCode: http.StatusOK,
							Header:     make(http.Header),
							Body:       io.NopCloser(strings.NewReader(result.response)),
						}, nil
					})}
					g := createGraphqlAPI(githubv4.NewClient(httpClient), httpClient, zaptest.NewLogger(t), time.Minute, nil)
					key := findPrKey{owner: "cresta", name: "gogithub", branch: "feature-branch"}
					g.findPrCache.Set(key, findPrValue{})
					var client GitHub = g
					create := client.CreatePullRequest
					if tc.draft {
						create = client.CreateDraftPullRequest
					}
					number, err := create(context.Background(), "repository-id", "main", "feature-branch", "PR title", "PR body")
					if result.wantErr {
						require.ErrorContains(t, err, "failed to create pull request:")
						require.ErrorContains(t, err, "head branch not found")
						require.Zero(t, number)
					} else {
						require.NoError(t, err)
						require.Equal(t, int64(42), number)
					}
					require.Equal(t, 1, requests)
					_, cached := g.findPrCache.Get(key)
					require.False(t, cached, "creating a pull request must invalidate the branch cache")
				})
			}
		})
	}
}

func newClientOrSkip(t *testing.T) GitHub {
	readEnvFile(t, ".")
	logger := zaptest.NewLogger(t)
	gh, err := NewGQLClient(context.Background(), logger, nil)
	if err != nil {
		t.Skipf("skipping test: %v", err)
	}
	return gh
}

func TestGithubGraphQLAPI_GetAccessToken(t *testing.T) {
	gh := newClientOrSkip(t)
	tok, err := gh.GetAccessToken(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, tok)
}

func TestGithubGraphQLAPI_RepositoryInfo(t *testing.T) {
	gh := newClientOrSkip(t)
	repo, err := gh.RepositoryInfo(context.Background(), "cresta", "gogithub")
	require.NoError(t, err)
	require.Equal(t, "main", string(repo.Repository.DefaultBranchRef.Name))
}

func TestGithubGraphQLAPI_Self(t *testing.T) {
	gh := newClientOrSkip(t)
	self, err := gh.Self(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, self)
}
