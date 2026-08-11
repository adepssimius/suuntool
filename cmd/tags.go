package cmd

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/tajchert/suuntool/internal/api/endpoints"
	"github.com/tajchert/suuntool/internal/session"
)

var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "Your workout tag vocabulary",
	Long: `List and create the user tags you can attach to workouts.

'workouts edit' sets a workout's userTags by id, and a tag id is otherwise only
discoverable by finding a workout that already carries the tag. 'tags list' is
the dictionary that makes those ids addressable.`,
}

var tagsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List your tag vocabulary (GET /v1/user/tag)",
	Args:  cobra.NoArgs,
	Example: `  suuntool tags list
  suuntool tags list --format json
  suuntool tags list --format tsv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, _, err := authedClient()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), pickTimeout())
		defer cancel()
		list, err := endpoints.ListUserTags(ctx, c)
		if err != nil {
			return err
		}
		return emit(list)
	},
}

var tagsCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a tag (POST /v1/user/tag)",
	Long: `Add a tag to your vocabulary.

There is no delete route: DELETE and POST against /v1/user/tag/{id},
/v1/user/tags/{id} and /v1/user/tag/delete/{id} all answer exactly as an
unrouted path does, while a real route answers with an error envelope. Removing
a tag appears to require the Suunto app, so treat a name here as permanent and
run 'suuntool tags list' first to avoid near-duplicates.`,
	Args: cobra.ExactArgs(1),
	Example: `  suuntool tags create "with-company"
  suuntool tags create "long-run" --format json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, sess, err := authedClient()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), pickTimeout())
		defer cancel()
		raw, err := endpoints.CreateUserTag(ctx, c, args[0], session.TOTPHeaders(sess))
		if err != nil {
			return err
		}
		return emit(raw)
	},
}

func init() {
	tagsCmd.AddCommand(tagsListCmd, tagsCreateCmd)
	rootCmd.AddCommand(tagsCmd)
}
