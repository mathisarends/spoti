package cmd

import (
	"context"

	"github.com/mathisarends/spoti/internal/spotify"
	"github.com/spf13/cobra"
)

func newLibraryCmd() *cobra.Command {
	return group("library", "Manage saved tracks, albums, shows, and episodes",
		libraryListCmd(),
		libraryChangeCmd("add", "Save items to your library", "Saved", (*spotify.Client).SaveItems),
		libraryChangeCmd("remove", "Remove items from your library", "Removed", (*spotify.Client).RemoveItems),
		libraryContainsCmd())
}

func libraryListCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:     "list --type <type>",
		Short:   "List saved items of one type",
		Example: "  spoti library list --type album",
		Args:    cobra.NoArgs,
	})
	kind := requiredEnumFlag(cmd, "type", "kind of item to list", libraryKinds...)
	limit := limitFlag(cmd, 20, 50)
	cursor := cursorFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		n, offset := *limit.value, cursor.offset()
		page, err := client.SavedItems(cmd.Context(), kind.value, n, offset)
		if err != nil {
			return err
		}
		return writeItems(cmd, offsetPage(page, n, offset, fromSaved))
	}
	return cmd
}

type urisResult struct {
	URIs []string `json:"uris"`
}

func libraryChangeCmd(name, short, verb string, apply func(*spotify.Client, context.Context, []string) error) *cobra.Command {
	cmd := leaf(effectIdempotent, &cobra.Command{
		Use:   name + " <ref...>|--current",
		Short: short,
		Long: short + `.

References may mix tracks, albums, shows, and episodes. Either references or
--current is required.`,
		Example: "  spoti library " + name + " spotify:track:4u7EnebtmKWzUH433cf5Qv\n  spoti library " + name + " --current",
		Args:    refsOrCurrent(0),
	})
	currentFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, items, err := librarySelection(cmd, args)
		if err != nil {
			return err
		}
		if err := apply(client, cmd.Context(), items); err != nil {
			return err
		}
		return writeChange(cmd, urisResult{items}, verb+" "+plural(len(items), "item")+".")
	}
	return cmd
}

type savedStatus struct {
	URI   string `json:"uri"`
	Saved bool   `json:"saved"`
}

func libraryContainsCmd() *cobra.Command {
	cmd := leaf(effectRead, &cobra.Command{
		Use:     "contains <ref...>|--current",
		Short:   "Check whether items are saved in your library",
		Example: "  spoti library contains spotify:track:4u7EnebtmKWzUH433cf5Qv",
		Args:    refsOrCurrent(0),
	})
	currentFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		client, items, err := librarySelection(cmd, args)
		if err != nil {
			return err
		}
		saved, err := client.ContainsItems(cmd.Context(), items)
		if err != nil {
			return err
		}
		if len(saved) != len(items) {
			return failf(codeAPIError, "Spotify answered for %d of %d items", len(saved), len(items))
		}
		page := list[savedStatus]{Total: ptr(len(items))}
		for i, uri := range items {
			page.Items = append(page.Items, savedStatus{uri, saved[i]})
		}
		return writeList(cmd, page, func(s savedStatus) string {
			if s.Saved {
				return s.URI + "  saved"
			}
			return s.URI + "  not saved"
		})
	}
	return cmd
}

func librarySelection(cmd *cobra.Command, args []string) (*spotify.Client, []string, error) {
	refs, err := parseRefs(args, libraryKinds...)
	if err != nil {
		return nil, nil, err
	}
	client, err := newClient()
	if err != nil {
		return nil, nil, err
	}
	items, err := selectItems(cmd.Context(), cmd, client, refs, libraryKinds...)
	return client, items, err
}
