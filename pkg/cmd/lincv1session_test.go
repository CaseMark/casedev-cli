// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/CaseMark/casedev-cli/internal/mocktest"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
)

func TestLincV1SessionsCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "create",
			"--capability-policy", "read_only",
			"--conversation-key", "conversationKey",
			"--document-template-slug", "[string]",
			"--extension", "[{content: content, path: path}]",
			"--idle-timeout-ms", "0",
			"--include-document-templates=true",
			"--index-enabled=true",
			"--model", "model",
			"--model-fallback", "string",
			"--owner-key", "ownerKey",
			"--runtime-retention", "indefinite",
			"--runtime-retention-days", "1",
			"--scoped-api-key", "scopedApiKey",
			"--service-tier", "default",
			"--skills-delivery", "local",
			"--skill-slug", "[string]",
			"--tags", "{foo: string}",
			"--title", "title",
			"--vault-id", "[string]",
			"--vault-scope", "[{objectIds: [string], vaultId: vaultId}]",
			"--workspace-key", "workspaceKey",
			"--ai-reporting-tags", "ai-reporting-tags",
			"--ai-reporting-user", "ai-reporting-user",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(lincV1SessionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "create",
			"--capability-policy", "read_only",
			"--conversation-key", "conversationKey",
			"--document-template-slug", "[string]",
			"--extension.content", "content",
			"--extension.path", "path",
			"--idle-timeout-ms", "0",
			"--include-document-templates=true",
			"--index-enabled=true",
			"--model", "model",
			"--model-fallback", "string",
			"--owner-key", "ownerKey",
			"--runtime-retention", "indefinite",
			"--runtime-retention-days", "1",
			"--scoped-api-key", "scopedApiKey",
			"--service-tier", "default",
			"--skills-delivery", "local",
			"--skill-slug", "[string]",
			"--tags", "{foo: string}",
			"--title", "title",
			"--vault-id", "[string]",
			"--vault-scope.object-ids", "[string]",
			"--vault-scope.vault-id", "vaultId",
			"--workspace-key", "workspaceKey",
			"--ai-reporting-tags", "ai-reporting-tags",
			"--ai-reporting-user", "ai-reporting-user",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"capabilityPolicy: read_only\n" +
			"conversationKey: conversationKey\n" +
			"documentTemplateSlugs:\n" +
			"  - string\n" +
			"extensions:\n" +
			"  - content: content\n" +
			"    path: path\n" +
			"idleTimeoutMs: 0\n" +
			"includeDocumentTemplates: true\n" +
			"indexEnabled: true\n" +
			"model: model\n" +
			"modelFallbacks:\n" +
			"  - string\n" +
			"ownerKey: ownerKey\n" +
			"runtimeRetention: indefinite\n" +
			"runtimeRetentionDays: 1\n" +
			"scopedApiKey: scopedApiKey\n" +
			"serviceTier: default\n" +
			"skillsDelivery: local\n" +
			"skillSlugs:\n" +
			"  - string\n" +
			"tags:\n" +
			"  foo: string\n" +
			"title: title\n" +
			"vaultIds:\n" +
			"  - string\n" +
			"vaultScopes:\n" +
			"  - objectIds:\n" +
			"      - string\n" +
			"    vaultId: vaultId\n" +
			"workspaceKey: workspaceKey\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "create",
			"--ai-reporting-tags", "ai-reporting-tags",
			"--ai-reporting-user", "ai-reporting-user",
		)
	})
}

func TestLincV1SessionsDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "delete",
			"--id", "id",
			"--reason", "user_deleted",
		)
	})
}

func TestLincV1SessionsCancel(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "cancel",
			"--id", "id",
			"--clear-queue=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("clearQueue: true")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "cancel",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsDeleteIndex(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "delete-index",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsDeleteOwnerIndex(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "delete-owner-index",
			"--owner-key", "ownerKey",
		)
	})
}

func TestLincV1SessionsIndex(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "index",
			"--id", "id",
			"--force-reindex=true",
			"--owner-key", "ownerKey",
			"--sync=true",
			"--tags", "{foo: string}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"forceReindex: true\n" +
			"ownerKey: ownerKey\n" +
			"sync: true\n" +
			"tags:\n" +
			"  foo: string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "index",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsIngestEvents(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "ingest-events",
			"--id", "id",
			"--frame", "{event: {foo: bar}, seq: 1, type: type}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(lincV1SessionsIngestEvents)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "ingest-events",
			"--id", "id",
			"--frame.event", "{foo: bar}",
			"--frame.seq", "1",
			"--frame.type", "type",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"frames:\n" +
			"  - event:\n" +
			"      foo: bar\n" +
			"    seq: 1\n" +
			"    type: type\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "ingest-events",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsReplaceScope(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "replace-scope",
			"--id", "id",
			"--vault-id", "string",
			"--vault-scope", "{objectIds: [string], vaultId: vaultId}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(lincV1SessionsReplaceScope)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "replace-scope",
			"--id", "id",
			"--vault-id", "string",
			"--vault-scope.object-ids", "[string]",
			"--vault-scope.vault-id", "vaultId",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"vaultIds:\n" +
			"  - string\n" +
			"vaultScopes:\n" +
			"  - objectIds:\n" +
			"      - string\n" +
			"    vaultId: vaultId\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "replace-scope",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsRetrieveChunks(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "retrieve-chunks",
			"--id", "id",
			"--end", "0",
			"--start", "0",
		)
	})
}

func TestLincV1SessionsRetrieveEvents(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "retrieve-events",
			"--id", "id",
			"--after-seq", "0",
			"--cursor", "0",
			"--exclude-event-type", "string",
			"--limit", "1",
			"--order", "asc",
			"--type", "string",
		)
	})
}

func TestLincV1SessionsRetrieveMessages(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "retrieve-messages",
			"--id", "id",
			"--after-seq", "0",
			"--cursor", "0",
			"--limit", "1",
		)
	})
}

func TestLincV1SessionsRetrieveState(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "retrieve-state",
			"--id", "id",
		)
	})
}

func TestLincV1SessionsSearch(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "search",
			"--query", "x",
			"--exclude-session-id", "string",
			"--max-chunks-per-session", "1",
			"--method", "hybrid",
			"--owner-key", "ownerKey",
			"--session-id", "string",
			"--since", "'2019-12-27T18:11:19.117Z'",
			"--tags", "{foo: string}",
			"--top-k", "1",
			"--until", "'2019-12-27T18:11:19.117Z'",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"query: x\n" +
			"excludeSessionIds:\n" +
			"  - string\n" +
			"maxChunksPerSession: 1\n" +
			"method: hybrid\n" +
			"ownerKey: ownerKey\n" +
			"sessionIds:\n" +
			"  - string\n" +
			"since: '2019-12-27T18:11:19.117Z'\n" +
			"tags:\n" +
			"  foo: string\n" +
			"topK: 1\n" +
			"until: '2019-12-27T18:11:19.117Z'\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "search",
		)
	})
}

func TestLincV1SessionsSendRpc(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"linc:v1:sessions", "send-rpc",
			"--id", "id",
			"--type", "type",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"type: type\n" +
			"id: id\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"linc:v1:sessions", "send-rpc",
			"--id", "id",
		)
	})
}
