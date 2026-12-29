# gogithub
A wrapper of a github wrapper

Use `CreateDraftPullRequest` to create a draft pull request. It takes the same
arguments as `CreatePullRequest` and returns the pull request number:

```go
number, err := client.CreateDraftPullRequest(ctx, repositoryID, "main", "feature-branch", "PR title", "PR body")
```

`CreatePullRequest` continues to create pull requests that are ready for review.
