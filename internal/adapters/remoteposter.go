package adapters

import (
	"context"
	"net/http"
	"os"

	"github.com/ekalinin/github-markdown-toc.go/v2/internal/core/mdsplit"
)

type RemotePoster struct {
	client *http.Client
}

func NewRemotePoster() *RemotePoster {
	return NewRemotePosterWithClient(NewHTTPClient())
}

func NewRemotePosterWithClient(client *http.Client) *RemotePoster {
	return &RemotePoster{client: client}
}

func (r *RemotePoster) Post(ctx context.Context, url, token, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return r.PostBody(ctx, url, token, mdsplit.WithoutFrontMatter(body))
}

func (r *RemotePoster) PostBody(ctx context.Context, url, token string, body []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return HttpPostBody(ctx, r.client, url, body, token)
}
