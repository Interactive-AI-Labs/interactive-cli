package cmd

import (
	"fmt"
	"io"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/inputs"
	"github.com/Interactive-AI-Labs/interactive-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	integrationConversationList platform.IntegrationConversationListOptions
	integrationReplyKey         string
	integrationReplyText        string
	integrationReplyStdin       bool
)

var integrationConversationsCmd = &cobra.Command{
	Use:     "conversations",
	Aliases: []string{"conversation"},
	Short:   "Read and answer the conversations an integration carries",
	Long: `Read the conversations customers have through a project's integrations, answer the
ones people have taken over, and give them back to the agent.`,
}

var integrationConversationListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List conversations",
	Long:    "List conversations, the most recently active first.",
	Example: `  iai integrations conversations list --waiting
  iai integrations conversations list --integration support-telegram --limit 20
  iai integrations conversations list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		conversations, raw, err := client.ListIntegrationConversations(
			cmd.Context(), pCtx.orgId, pCtx.projectId, integrationConversationList,
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationConversations(
				out, conversations, integrationConversationList.Limit,
			)
		})
	},
}

var integrationConversationGetCmd = &cobra.Command{
	Use:     "get <conversation_id>",
	Aliases: []string{"describe", "desc"},
	Short:   "Show a conversation with its messages",
	Example: `  iai integrations conversations get 5f0c1a2e
  iai integrations conversations get 5f0c1a2e --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		conversation, raw, err := client.GetIntegrationConversation(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		return printIntegration(out, raw, func() error {
			return output.PrintIntegrationConversation(out, conversation)
		})
	},
}

var integrationConversationReplyCmd = &cobra.Command{
	Use:   "reply <conversation_id>",
	Short: "Send a reply to the customer",
	Long: `Send a reply to the customer as a person. Some providers have people answer in their
own inbox instead; 'iai integrations catalog <id>' says which.`,
	Example: `  iai integrations conversations reply 5f0c1a2e --text "Your refund is on its way."
  iai integrations conversations reply 5f0c1a2e --text-stdin < reply.txt`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var stdin io.Reader
		if integrationReplyStdin {
			stdin = cmd.InOrStdin()
		}
		text, err := inputs.ResolveReplyText(integrationReplyText, stdin)
		if err != nil {
			return err
		}
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		if err := client.ReplyIntegrationConversation(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
			platform.IntegrationReply{Text: text, IdempotencyKey: integrationReplyKey},
		); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Reply queued for conversation %s\n", args[0])
		return nil
	},
}

var integrationConversationGiveBackCmd = &cobra.Command{
	Use:     "give-back <conversation_id>",
	Short:   "Give a conversation back to the agent",
	Example: `  iai integrations conversations give-back 5f0c1a2e`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pCtx, client, err := integrationProjectClient(cmd)
		if err != nil {
			return err
		}
		if err := client.GiveBackIntegrationConversation(
			cmd.Context(), pCtx.orgId, pCtx.projectId, args[0],
		); err != nil {
			return err
		}
		fmt.Fprintf(
			cmd.OutOrStdout(), "Conversation %s is going back to the agent\n", args[0],
		)
		return nil
	},
}

func init() {
	addIntegrationOutputFlags(integrationConversationListCmd, integrationConversationGetCmd)
	f := integrationConversationListCmd.Flags()
	f.BoolVar(&integrationConversationList.Waiting, "waiting", false,
		"Only conversations people have taken over, the longest wait first")
	f.StringVar(&integrationConversationList.Integration, "integration", "",
		"Only conversations of this integration")
	f.IntVar(&integrationConversationList.Limit, "limit", 50, "Conversations per page")
	f.StringVar(&integrationConversationList.Before, "cursor", "",
		"ID of the last conversation on the previous page")

	f = integrationConversationReplyCmd.Flags()
	f.StringVar(&integrationReplyText, "text", "", "Reply text")
	f.BoolVar(&integrationReplyStdin, "text-stdin", false, "Read the reply text from stdin")
	f.StringVar(&integrationReplyKey, "idempotency-key", "",
		"Any unique value; sending the same one again does not repeat the reply")
	integrationConversationReplyCmd.MarkFlagsMutuallyExclusive("text", "text-stdin")
	integrationConversationReplyCmd.MarkFlagsOneRequired("text", "text-stdin")

	integrationConversationsCmd.AddCommand(
		integrationConversationListCmd,
		integrationConversationGetCmd,
		integrationConversationReplyCmd,
		integrationConversationGiveBackCmd,
	)
	integrationsCmd.AddCommand(integrationConversationsCmd)
}
