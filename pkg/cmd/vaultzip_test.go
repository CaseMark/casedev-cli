// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/CaseMark/casedev-cli/internal/mocktest"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
)

func TestVaultZipsCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"vault:zips", "create",
			"--id", "id",
			"--entry", "{objectId: objectId, path: path, vaultId: vaultId}",
			"--filename", "filename",
			"--idempotency-key", "x",
			"--client-reference", "clientReference",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(vaultZipsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"vault:zips", "create",
			"--id", "id",
			"--entry.object-id", "objectId",
			"--entry.path", "path",
			"--entry.vault-id", "vaultId",
			"--filename", "filename",
			"--idempotency-key", "x",
			"--client-reference", "clientReference",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"entries:\n" +
			"  - objectId: objectId\n" +
			"    path: path\n" +
			"    vaultId: vaultId\n" +
			"filename: filename\n" +
			"clientReference: clientReference\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"vault:zips", "create",
			"--id", "id",
			"--idempotency-key", "x",
		)
	})
}

func TestVaultZipsRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"vault:zips", "retrieve",
			"--id", "id",
			"--zip-id", "zipId",
		)
	})
}
