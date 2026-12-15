// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/CaseMark/casedev-cli/internal/apiquery"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
	"github.com/CaseMark/casedev-go"
	"github.com/urfave/cli/v3"
)

var lincV1SessionsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Creates a native Linc session in a sandboxed runtime with scoped Case.dev\ncredentials. This endpoint starts the sandbox actor only; messages and event\nreplay use separate endpoints.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "capability-policy",
			Usage:    "Optional server-enforced capability profile. read_only grants only retrieval/inference service reads; session event ingestion remains bound to the exact managed runtime credential.",
			BodyPath: "capabilityPolicy",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-key",
			Usage:    "Stable conversation identity within workspaceKey. Required in workspace mode and idempotent for repeated creates.",
			BodyPath: "conversationKey",
		},
		&requestflag.Flag[any]{
			Name:     "document-template-slug",
			Usage:    "Specific document template slugs to inject into the using-document-templates skill.",
			BodyPath: "documentTemplateSlugs",
		},
		&requestflag.Flag[any]{
			Name:     "extension",
			Usage:    "Optional caller-supplied executable tool files to install into .linc/extensions/ before the agent starts. Only supported for standalone sessions without capabilityPolicy: read_only. Rejected with a 400 on persistent (workspaceKey/conversationKey) or read_only sessions. At most 10 files, 64KB each, 256KB total. Extension destinations and content hashes are recorded in the session-created audit event; raw code is not logged.",
			BodyPath: "extensions",
		},
		&requestflag.Flag[*int64]{
			Name:     "idle-timeout-ms",
			BodyPath: "idleTimeoutMs",
		},
		&requestflag.Flag[*bool]{
			Name:     "include-document-templates",
			Usage:    "When true, inject all active org document templates into the using-document-templates skill.",
			BodyPath: "includeDocumentTemplates",
		},
		&requestflag.Flag[bool]{
			Name:     "index-enabled",
			Usage:    "Opt-in flag enabling asynchronous conversation chunking and hybrid RAG indexing after each agent turn completes.",
			Default:  false,
			BodyPath: "indexEnabled",
		},
		&requestflag.Flag[*string]{
			Name:     "model",
			BodyPath: "model",
		},
		&requestflag.Flag[[]string]{
			Name:     "model-fallback",
			Usage:    "Optional ordered availability fallbacks for this session. Requires an explicit model. An empty array disables fallbacks; omission preserves existing runtime behavior. Linc switches within the same session, preserving context.",
			BodyPath: "modelFallbacks",
		},
		&requestflag.Flag[*string]{
			Name:     "owner-key",
			Usage:    "Optional caller-defined opaque owner identifier used to scope cross-session hybrid RAG search.",
			BodyPath: "ownerKey",
		},
		&requestflag.Flag[string]{
			Name:     "runtime-retention",
			Usage:    "indefinite keeps the runtime and its saved state until the session (or, in workspace mode, its last conversation) is deleted, so a chat can resume after any idle gap. The default in workspace mode; standalone chats opt in with it, one-off runs leave it unset. Raises an existing workspace to indefinite. Mutually exclusive with runtimeRetentionDays.",
			BodyPath: "runtimeRetention",
		},
		&requestflag.Flag[int64]{
			Name:     "runtime-retention-days",
			Usage:    "Days the runtime and its saved state are kept after the last activity. Defaults to 1 for standalone sessions; workspace-mode conversations (workspaceKey) and the C3 system key default to indefinite (see runtimeRetention). Once they are deleted, commands to the session answer 410 linc_runtime_expired; its events stay readable. A workspace keeps the value it was created with; a larger value on a later conversation raises it. Applies to Vercel Sandbox runtimes; accepted and stored on Daytona, where it has no effect. Mutually exclusive with runtimeRetention.",
			Default:  1,
			BodyPath: "runtimeRetentionDays",
		},
		&requestflag.Flag[*string]{
			Name:     "scoped-api-key",
			Usage:    "Optional caller-provided scoped Case.dev API key for the runtime.",
			BodyPath: "scopedApiKey",
		},
		&requestflag.Flag[string]{
			Name:     "service-tier",
			Usage:    "Processing tier for eligible OpenAI GPT models. Priority provides lower latency at premium cost.",
			BodyPath: "serviceTier",
		},
		&requestflag.Flag[string]{
			Name:     "skills-delivery",
			Usage:    "Defaults to local preinstallation. MCP is an opt-in, org-allowlisted rollout on a separately pinned image; requires a new standalone session and no skillSlugs preinstallation. Execution remains content-approval gated.",
			BodyPath: "skillsDelivery",
		},
		&requestflag.Flag[any]{
			Name:     "skill-slug",
			Usage:    "Skills API slugs to install into the runtime sandbox before the native session starts.",
			BodyPath: "skillSlugs",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "Optional flat string key-value tags stored on indexed session chunks for caller filtering.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "title",
			BodyPath: "title",
		},
		&requestflag.Flag[any]{
			Name:     "vault-id",
			Usage:    "Legacy explicit whole-vault scope. Mutually exclusive with vaultScopes.",
			BodyPath: "vaultIds",
		},
		&requestflag.Flag[any]{
			Name:     "vault-scope",
			Usage:    "Exact object allowlist per vault. Empty objectIds denies object access for that vault. Mutually exclusive with vaultIds.",
			BodyPath: "vaultScopes",
		},
		&requestflag.Flag[string]{
			Name:     "workspace-key",
			Usage:    "Opt-in persistent workspace identity. Requires conversationKey. Omit both fields to preserve isolated legacy session behavior.",
			BodyPath: "workspaceKey",
		},
		&requestflag.Flag[string]{
			Name:       "ai-reporting-tags",
			HeaderPath: "ai-reporting-tags",
		},
		&requestflag.Flag[string]{
			Name:       "ai-reporting-user",
			HeaderPath: "ai-reporting-user",
		},
	},
	Action:          handleLincV1SessionsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"extension": {
		&requestflag.InnerFlag[string]{
			Name:                  "extension.content",
			Usage:                 "UTF-8 tool file content, at most 64KB.",
			InnerField:            "content",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "extension.path",
			Usage:                 `Bare .ts/.js filename or one-level subdir (e.g. create-automations.ts or automations/index.ts). Each directory must include exactly one index.ts or index.js entrypoint; helper files may accompany it. Platform names (casedev/subagent), root index.ts/index.js, node_modules, hidden top-level names, absolute paths, "..", and other extensions or nesting are rejected.`,
			InnerField:            "path",
			OuterIsArrayOfObjects: true,
		},
	},
	"vault-scope": {
		&requestflag.InnerFlag[[]string]{
			Name:                  "vault-scope.object-ids",
			InnerField:            "objectIds",
			OuterIsArrayOfObjects: true,
		},
		&requestflag.InnerFlag[string]{
			Name:                  "vault-scope.vault-id",
			InnerField:            "vaultId",
			OuterIsArrayOfObjects: true,
		},
	},
})

var lincV1SessionsDelete = cli.Command{
	Name:    "delete",
	Usage:   "End native Linc session",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "reason",
			Usage:     "Why the session is being ended; recorded in the linc.session.ended event payload. Unknown values fall back to user_deleted. The replaced_* values distinguish automatic session replacement (e.g. by C3) from a user-initiated deletion.",
			Default:   "user_deleted",
			QueryPath: "reason",
		},
	},
	Action:          handleLincV1SessionsDelete,
	HideHelpCommand: true,
}

var lincV1SessionsCancel = cli.Command{
	Name:    "cancel",
	Usage:   "Sends an abort RPC to the session runtime, ending the current turn while keeping\nthe session alive. Body handling is intentionally lenient — cancel is a stop\ncontrol, so unknown fields are ignored and an invalid or missing body is treated\nas empty rather than rejected.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[bool]{
			Name:     "clear-queue",
			Usage:    "Also clear queued steering/follow-up messages so the abort leaves the agent fully idle. Cleared texts are returned in the `response.data.clearedQueue` field of the response body. Without it, messages still queued when the abort settles are auto-continued as a new run. Runtimes older than the Linc release that supports this flag ignore it: the abort still happens but the queue is left untouched.",
			BodyPath: "clearQueue",
		},
	},
	Action:          handleLincV1SessionsCancel,
	HideHelpCommand: true,
}

var lincV1SessionsDeleteIndex = cli.Command{
	Name:    "delete-index",
	Usage:   "Removes all indexed conversation chunks for an owned Linc session and resets its\nindexing watermark.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLincV1SessionsDeleteIndex,
	HideHelpCommand: true,
}

var lincV1SessionsDeleteOwnerIndex = cli.Command{
	Name:    "delete-owner-index",
	Usage:   "Removes all indexed conversation chunks belonging to the caller organization and\nownerKey. Intended for user deletion and privacy compliance.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "owner-key",
			Usage:     "Opaque ownerKey whose indexed chunks should be purged.",
			Required:  true,
			QueryPath: "ownerKey",
		},
	},
	Action:          handleLincV1SessionsDeleteOwnerIndex,
	HideHelpCommand: true,
}

var lincV1SessionsIndex = cli.Command{
	Name:    "index",
	Usage:   "Enqueues (or runs synchronously when sync=true) incremental conversation\nchunking and embedding for an owned Linc session.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[bool]{
			Name:     "force-reindex",
			Default:  false,
			BodyPath: "forceReindex",
		},
		&requestflag.Flag[*string]{
			Name:     "owner-key",
			BodyPath: "ownerKey",
		},
		&requestflag.Flag[bool]{
			Name:     "sync",
			Default:  false,
			BodyPath: "sync",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			BodyPath: "tags",
		},
	},
	Action:          handleLincV1SessionsIndex,
	HideHelpCommand: true,
}

var lincV1SessionsIngestEvents = requestflag.WithInnerFlags(cli.Command{
	Name:    "ingest-events",
	Usage:   "Runtime ingest endpoint for sandbox runtimes. Frames are persisted for replay;\nterminal frames emit the durable Linc session ended webhook.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "frame",
			Usage:    "Native Linc event frames to persist for replay.",
			Required: true,
			BodyPath: "frames",
		},
	},
	Action:          handleLincV1SessionsIngestEvents,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"frame": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "frame.event",
			Usage:      "Native Linc event payload.",
			InnerField: "event",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "frame.seq",
			Usage:      "Monotonic native event sequence number.",
			InnerField: "seq",
		},
		&requestflag.InnerFlag[string]{
			Name:       "frame.type",
			Usage:      "Native Linc event type.",
			InnerField: "type",
		},
	},
})

var lincV1SessionsReplaceScope = requestflag.WithInnerFlags(cli.Command{
	Name:    "replace-scope",
	Usage:   "Stops the conversation worker, applies a newly authorized object scope, revokes\nits prior managed credential, and resumes the same native conversation in its\nexisting workspace.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "vault-id",
			Usage:    "Legacy whole-vault scope. Mutually exclusive with vaultScopes.",
			BodyPath: "vaultIds",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "vault-scope",
			Usage:    "Authoritative object allowlist for the next and later turns.",
			BodyPath: "vaultScopes",
		},
	},
	Action:          handleLincV1SessionsReplaceScope,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"vault-scope": {
		&requestflag.InnerFlag[[]string]{
			Name:       "vault-scope.object-ids",
			InnerField: "objectIds",
		},
		&requestflag.InnerFlag[string]{
			Name:       "vault-scope.vault-id",
			InnerField: "vaultId",
		},
	},
})

var lincV1SessionsRetrieveChunks = cli.Command{
	Name:    "retrieve-chunks",
	Usage:   "Returns full indexed conversation chunks by 0-based chunk index (maximum 10\nchunks per call) to expand surrounding context around a session search hit.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:      "end",
			Usage:     "0-based ending chunk index (inclusive). Defaults to start. Maximum window is 10 chunks.",
			QueryPath: "end",
		},
		&requestflag.Flag[int64]{
			Name:      "start",
			Usage:     "0-based starting chunk index (inclusive).",
			Default:   0,
			QueryPath: "start",
		},
	},
	Action:          handleLincV1SessionsRetrieveChunks,
	HideHelpCommand: true,
}

var lincV1SessionsRetrieveEvents = cli.Command{
	Name:    "retrieve-events",
	Usage:   "Returns persisted native Pi/Linc event envelopes after the requested cursor.\nLive delivery is handled by the Linc stream service.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:      "after-seq",
			Usage:     "Alias for cursor. Ignored when cursor is also provided.",
			QueryPath: "afterSeq",
		},
		&requestflag.Flag[int64]{
			Name:      "cursor",
			Usage:     "Replay events with a sequence number greater than this cursor.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[[]string]{
			Name:      "exclude-event-type",
			Usage:     "Comma-separated Linc event types to omit from replay.",
			QueryPath: "excludeEventTypes",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of events to return.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "order",
			Usage:     "asc (default) replays oldest first. desc returns the newest events first, still after the cursor, so a small limit reads only the latest events.",
			Default:   "asc",
			QueryPath: "order",
		},
		&requestflag.Flag[[]string]{
			Name:      "type",
			Usage:     "Comma-separated Linc event types to return; other types are omitted.",
			QueryPath: "types",
		},
	},
	Action:          handleLincV1SessionsRetrieveEvents,
	HideHelpCommand: true,
}

var lincV1SessionsRetrieveMessages = cli.Command{
	Name:    "retrieve-messages",
	Usage:   "Returns completed Pi/Linc message entries derived from durable native Linc\nevents. This is the stable session-message read model for callers that need to\npersist or recover chat history without depending on a live SSE stream.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[int64]{
			Name:      "after-seq",
			Usage:     "Alias for cursor. Ignored when cursor is also provided.",
			QueryPath: "afterSeq",
		},
		&requestflag.Flag[int64]{
			Name:      "cursor",
			Usage:     "Replay messages with a source event sequence number greater than this cursor.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of source events to scan for completed messages.",
			QueryPath: "limit",
		},
	},
	Action:          handleLincV1SessionsRetrieveMessages,
	HideHelpCommand: true,
}

var lincV1SessionsRetrieveState = cli.Command{
	Name:    "retrieve-state",
	Usage:   "Get native Linc session state",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleLincV1SessionsRetrieveState,
	HideHelpCommand: true,
}

var lincV1SessionsSearch = cli.Command{
	Name:    "search",
	Usage:   "Search across indexed Linc conversation chunks using parallel semantic vector\nsearch (casemark/embed-v2) and full-text lexical search (english + normalized\nsimple tokens for hard numbers, phone numbers, dates, and codes), fused via\nReciprocal Rank Fusion.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "query",
			Usage:    "Search query (concepts, ideas, decisions, or hard numbers).",
			Required: true,
			BodyPath: "query",
		},
		&requestflag.Flag[[]string]{
			Name:     "exclude-session-id",
			Usage:    "Optional Linc session IDs to exclude (for example, the active session).",
			BodyPath: "excludeSessionIds",
		},
		&requestflag.Flag[int64]{
			Name:     "max-chunks-per-session",
			Default:  3,
			BodyPath: "maxChunksPerSession",
		},
		&requestflag.Flag[string]{
			Name:     "method",
			Usage:    `Allowed values: "hybrid", "vector", "lexical".`,
			Default:  "hybrid",
			BodyPath: "method",
		},
		&requestflag.Flag[string]{
			Name:     "owner-key",
			Usage:    "Optional opaque owner scope set at session creation.",
			BodyPath: "ownerKey",
		},
		&requestflag.Flag[[]string]{
			Name:     "session-id",
			Usage:    "Optional allowlist of Linc session IDs to search.",
			BodyPath: "sessionIds",
		},
		&requestflag.Flag[any]{
			Name:     "since",
			Usage:    "Optional inclusive lower bound on chunk message timestamp (ISO-8601).",
			BodyPath: "since",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "Optional flat key-value tag filter (JSONB containment).",
			BodyPath: "tags",
		},
		&requestflag.Flag[int64]{
			Name:     "top-k",
			Default:  10,
			BodyPath: "topK",
		},
		&requestflag.Flag[any]{
			Name:     "until",
			Usage:    "Optional inclusive upper bound on chunk message timestamp (ISO-8601).",
			BodyPath: "until",
		},
	},
	Action:          handleLincV1SessionsSearch,
	HideHelpCommand: true,
}

var lincV1SessionsSendRpc = cli.Command{
	Name:    "send-rpc",
	Usage:   "Forwards a native Pi/Linc RPC command object to the sandbox-local Linc bridge\nunchanged. The route returns after Pi accepts or rejects the command; native\nevents are read through the events endpoint.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "Native Pi/Linc RPC command type. Prompt commands also require a string id for idempotency.",
			Required: true,
			BodyPath: "type",
		},
		&requestflag.Flag[string]{
			Name:     "id",
			Usage:    "Command idempotency key. Required when type is prompt.",
			BodyPath: "id",
		},
	},
	Action:          handleLincV1SessionsSendRpc,
	HideHelpCommand: true,
}

func handleLincV1SessionsCreate(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionNewParams{}

	return client.Linc.V1.Sessions.New(ctx, params, options...)
}

func handleLincV1SessionsDelete(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionDeleteParams{}

	return client.Linc.V1.Sessions.Delete(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsCancel(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionCancelParams{}

	return client.Linc.V1.Sessions.Cancel(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsDeleteIndex(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	return client.Linc.V1.Sessions.DeleteIndex(ctx, cmd.Value("id").(string), options...)
}

func handleLincV1SessionsDeleteOwnerIndex(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionDeleteOwnerIndexParams{}

	return client.Linc.V1.Sessions.DeleteOwnerIndex(ctx, params, options...)
}

func handleLincV1SessionsIndex(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionIndexParams{}

	return client.Linc.V1.Sessions.Index(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsIngestEvents(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionIngestEventsParams{}

	return client.Linc.V1.Sessions.IngestEvents(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsReplaceScope(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionReplaceScopeParams{}

	return client.Linc.V1.Sessions.ReplaceScope(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsRetrieveChunks(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionGetChunksParams{}

	return client.Linc.V1.Sessions.GetChunks(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsRetrieveEvents(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionGetEventsParams{}

	return client.Linc.V1.Sessions.GetEvents(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsRetrieveMessages(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionGetMessagesParams{}

	return client.Linc.V1.Sessions.GetMessages(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}

func handleLincV1SessionsRetrieveState(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	return client.Linc.V1.Sessions.GetState(ctx, cmd.Value("id").(string), options...)
}

func handleLincV1SessionsSearch(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionSearchParams{}

	return client.Linc.V1.Sessions.Search(ctx, params, options...)
}

func handleLincV1SessionsSendRpc(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomcasemarkcasedevgo.LincV1SessionSendRpcParams{}

	return client.Linc.V1.Sessions.SendRpc(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
}
