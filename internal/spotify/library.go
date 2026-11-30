package spotify

import (
	"context"
	"net/http"
	"strings"
)

const libraryBatchSize = 40

// SavedItems lists saved items of one kind: track, album, show, or episode.
func (c *Client) SavedItems(ctx context.Context, kind string, limit, offset int) (*Paging[SavedItem], error) {
	var out Paging[SavedItem]
	err := c.get(ctx, "/me/"+kind+"s", pageQuery(limit, offset), &out)
	return &out, err
}

func (c *Client) SaveItems(ctx context.Context, uris []string) error {
	return c.mutateLibrary(ctx, http.MethodPut, uris)
}

func (c *Client) RemoveItems(ctx context.Context, uris []string) error {
	return c.mutateLibrary(ctx, http.MethodDelete, uris)
}

func (c *Client) mutateLibrary(ctx context.Context, method string, uris []string) error {
	return inBatches(uris, libraryBatchSize, func(_ int, batch []string) error {
		return c.request(ctx, method, "/me/library", libraryQuery(batch), nil, nil)
	})
}

func (c *Client) ContainsItems(ctx context.Context, uris []string) ([]bool, error) {
	saved := make([]bool, 0, len(uris))
	err := inBatches(uris, libraryBatchSize, func(_ int, batch []string) error {
		var found []bool
		if err := c.get(ctx, "/me/library/contains", libraryQuery(batch), &found); err != nil {
			return err
		}
		saved = append(saved, found...)
		return nil
	})
	return saved, err
}

func libraryQuery(uris []string) map[string]string {
	return map[string]string{"uris": strings.Join(uris, ",")}
}
