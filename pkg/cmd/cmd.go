// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CaseMark/casedev-cli/internal/autocomplete"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "casedev",
		Usage:     "CLI for the casedev API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name:    "api-key",
				Usage:   "API key authentication. Use your case.dev API key (e.g., sk_case_your_api_key_here)",
				Sources: cli.EnvVars("CASEDEV_API_KEY"),
			},
			&cli.StringFlag{
				Name:  "environment",
				Usage: "Set the environment for API requests",
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "connectors:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1Fetch,
					&connectorsV1SyncLink,
					&connectorsV1Transfer,
				},
			},
			{
				Name:     "connectors:v1:applications:keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1ApplicationsKeysBind,
					&connectorsV1ApplicationsKeysRevoke,
				},
			},
			{
				Name:     "connectors:v1:installations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1InstallationsList,
					&connectorsV1InstallationsEnsure,
				},
			},
			{
				Name:     "connectors:v1:installations:tokens",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1InstallationsTokensCreate,
					&connectorsV1InstallationsTokensRevoke,
				},
			},
			{
				Name:     "connectors:v1:installations:vaults",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1InstallationsVaultsList,
					&connectorsV1InstallationsVaultsGrant,
					&connectorsV1InstallationsVaultsRevoke,
				},
			},
			{
				Name:     "connectors:v1:connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1ConnectionsCreate,
					&connectorsV1ConnectionsRetrieve,
					&connectorsV1ConnectionsList,
					&connectorsV1ConnectionsDelete,
					&connectorsV1ConnectionsBrowse,
					&connectorsV1ConnectionsCreateFolder,
					&connectorsV1ConnectionsCreateMicrosoftAdminApproval,
					&connectorsV1ConnectionsListContents,
					&connectorsV1ConnectionsResolveLink,
					&connectorsV1ConnectionsSearch,
					&connectorsV1ConnectionsUpdateAll,
				},
			},
			{
				Name:     "connectors:v1:links",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsV1LinksRetrieve,
					&connectorsV1LinksUpdate,
					&connectorsV1LinksList,
					&connectorsV1LinksDelete,
					&connectorsV1LinksListObjects,
					&connectorsV1LinksRetrieveSelectionRoot,
				},
			},
			{
				Name:     "system",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&systemListServices,
				},
			},
			{
				Name:     "compute:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeV1GetPricing,
					&computeV1GetUsage,
				},
			},
			{
				Name:     "compute:v1:environments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeV1EnvironmentsCreate,
					&computeV1EnvironmentsRetrieve,
					&computeV1EnvironmentsList,
					&computeV1EnvironmentsDelete,
					&computeV1EnvironmentsSetDefault,
				},
			},
			{
				Name:     "compute:v1:instance-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeV1InstanceTypesList,
				},
			},
			{
				Name:     "compute:v1:instances",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeV1InstancesCreate,
					&computeV1InstancesRetrieve,
					&computeV1InstancesList,
					&computeV1InstancesDelete,
				},
			},
			{
				Name:     "compute:v1:secrets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeV1SecretsCreate,
					&computeV1SecretsList,
					&computeV1SecretsDeleteGroup,
					&computeV1SecretsRetrieveGroup,
					&computeV1SecretsUpdateGroup,
				},
			},
			{
				Name:     "legal:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legalV1Docket,
					&legalV1Find,
					&legalV1GetCitations,
					&legalV1GetCitationsFromURL,
					&legalV1GetFullText,
					&legalV1ListCourts,
					&legalV1ListJurisdictions,
					&legalV1PatentSearch,
					&legalV1Research,
					&legalV1SecFiling,
					&legalV1SecXbrl,
					&legalV1Similar,
					&legalV1TrademarkSearch,
					&legalV1Verify,
				},
			},
			{
				Name:     "linc:v1:sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&lincV1SessionsCreate,
					&lincV1SessionsDelete,
					&lincV1SessionsCancel,
					&lincV1SessionsDeleteIndex,
					&lincV1SessionsDeleteOwnerIndex,
					&lincV1SessionsIndex,
					&lincV1SessionsIngestEvents,
					&lincV1SessionsReplaceScope,
					&lincV1SessionsRetrieveChunks,
					&lincV1SessionsRetrieveEvents,
					&lincV1SessionsRetrieveMessages,
					&lincV1SessionsRetrieveState,
					&lincV1SessionsSearch,
					&lincV1SessionsSendRpc,
				},
			},
			{
				Name:     "matters:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1Create,
					&mattersV1Retrieve,
					&mattersV1Update,
					&mattersV1List,
					&mattersV1Delete,
				},
			},
			{
				Name:     "matters:v1:purges",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1PurgesRetrieve,
				},
			},
			{
				Name:     "matters:v1:content-purges",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1ContentPurgesCreate,
					&mattersV1ContentPurgesRetrieve,
				},
			},
			{
				Name:     "matters:v1:agent-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1AgentTypesCreate,
					&mattersV1AgentTypesList,
				},
			},
			{
				Name:     "matters:v1:parties",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1PartiesCreate,
					&mattersV1PartiesRetrieve,
					&mattersV1PartiesUpdate,
					&mattersV1PartiesList,
				},
			},
			{
				Name:     "matters:v1:types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1TypesCreate,
					&mattersV1TypesRetrieve,
					&mattersV1TypesUpdate,
					&mattersV1TypesList,
				},
			},
			{
				Name:     "matters:v1:events:subscriptions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1EventsSubscriptionsCreate,
					&mattersV1EventsSubscriptionsList,
					&mattersV1EventsSubscriptionsDelete,
				},
			},
			{
				Name:     "matters:v1:log",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1LogCreate,
					&mattersV1LogList,
					&mattersV1LogExport,
				},
			},
			{
				Name:     "matters:v1:matter-parties",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1MatterPartiesCreate,
					&mattersV1MatterPartiesList,
				},
			},
			{
				Name:     "matters:v1:shares",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1SharesCreate,
					&mattersV1SharesList,
					&mattersV1SharesDelete,
				},
			},
			{
				Name:     "matters:v1:work-items",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mattersV1WorkItemsCreate,
					&mattersV1WorkItemsRetrieve,
					&mattersV1WorkItemsUpdate,
					&mattersV1WorkItemsList,
					&mattersV1WorkItemsDecide,
				},
			},
			{
				Name:     "llm",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmGetConfig,
				},
			},
			{
				Name:     "llm:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmV1CreateEmbedding,
					&llmV1ListModels,
				},
			},
			{
				Name:     "llm:v1:chat",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmV1ChatCreateCompletion,
				},
			},
			{
				Name:     "memory:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&memoryV1Create,
					&memoryV1Retrieve,
					&memoryV1List,
					&memoryV1Delete,
					&memoryV1DeleteAll,
					&memoryV1Search,
				},
			},
			{
				Name:     "media:v1:clips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mediaV1ClipsCreate,
					&mediaV1ClipsRetrieve,
				},
			},
			{
				Name:     "media:v1:transcripts:search",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mediaV1TranscriptsSearchCreate,
				},
			},
			{
				Name:     "media:v1:transcripts:retrieve",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mediaV1TranscriptsRetrieveCreate,
				},
			},
			{
				Name:     "ocr:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&ocrV1Retrieve,
					&ocrV1Download,
					&ocrV1Process,
				},
			},
			{
				Name:     "privilege:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&privilegeV1Detect,
				},
			},
			{
				Name:     "skills",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&skillsCreate,
					&skillsUpdate,
					&skillsDelete,
					&skillsCatalog,
					&skillsExport,
					&skillsRead,
					&skillsResolve,
				},
			},
			{
				Name:     "skills:custom",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&skillsCustomList,
				},
			},
			{
				Name:     "search:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&searchV1Answer,
					&searchV1Contents,
					&searchV1Search,
					&searchV1Similar,
				},
			},
			{
				Name:     "translate:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&translateV1Detect,
					&translateV1ListLanguages,
					&translateV1Translate,
					&translateV1TranslateDocument,
				},
			},
			{
				Name:     "translate:v1:jobs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&translateV1JobsRetrieve,
					&translateV1JobsDownload,
				},
			},
			{
				Name:     "usage:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&usageV1Retrieve,
				},
			},
			{
				Name:     "usage:v1:subscriptions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&usageV1SubscriptionsCreate,
					&usageV1SubscriptionsUpdate,
					&usageV1SubscriptionsList,
					&usageV1SubscriptionsDelete,
					&usageV1SubscriptionsTest,
				},
			},
			{
				Name:     "vault",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultCreate,
					&vaultRetrieve,
					&vaultUpdate,
					&vaultList,
					&vaultDelete,
					&vaultConfirmUpload,
					&vaultIngest,
					&vaultSearch,
					&vaultUpload,
				},
			},
			{
				Name:     "vault:assemblies",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultAssembliesCreate,
					&vaultAssembliesRetrieve,
				},
			},
			{
				Name:     "vault:zips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultZipsCreate,
					&vaultZipsRetrieve,
				},
			},
			{
				Name:     "vault:folders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultFoldersCreate,
					&vaultFoldersList,
					&vaultFoldersMove,
				},
			},
			{
				Name:     "vault:events:subscriptions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultEventsSubscriptionsCreate,
					&vaultEventsSubscriptionsUpdate,
					&vaultEventsSubscriptionsList,
					&vaultEventsSubscriptionsDelete,
					&vaultEventsSubscriptionsTest,
				},
			},
			{
				Name:     "vault:groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultGroupsCreate,
					&vaultGroupsUpdate,
					&vaultGroupsList,
					&vaultGroupsDelete,
				},
			},
			{
				Name:     "vault:multipart",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultMultipartAbort,
					&vaultMultipartComplete,
					&vaultMultipartGetPartURLs,
					&vaultMultipartInit,
				},
			},
			{
				Name:     "vault:objects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultObjectsRetrieve,
					&vaultObjectsUpdate,
					&vaultObjectsList,
					&vaultObjectsDelete,
					&vaultObjectsAppend,
					&vaultObjectsCreatePresignedURL,
					&vaultObjectsDownload,
					&vaultObjectsGetChunks,
					&vaultObjectsGetOcrWords,
					&vaultObjectsGetPages,
					&vaultObjectsGetText,
					&vaultObjectsMerge,
					&vaultObjectsMove,
					&vaultObjectsOrganize,
					&vaultObjectsToPdf,
				},
			},
			{
				Name:     "vault:memory",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&vaultMemoryCreate,
					&vaultMemoryUpdate,
					&vaultMemoryList,
					&vaultMemoryDelete,
					&vaultMemorySearch,
				},
			},
			{
				Name:     "voice:streaming",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceStreamingGetURL,
				},
			},
			{
				Name:     "voice:boost-list",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceBoostListExtract,
					&voiceBoostListGenerate,
				},
			},
			{
				Name:     "voice:transcription",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceTranscriptionCreate,
					&voiceTranscriptionRetrieve,
					&voiceTranscriptionDelete,
				},
			},
			{
				Name:     "voice:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceV1ListVoices,
				},
			},
			{
				Name:     "webhooks:v1:endpoints",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhooksV1EndpointsCreate,
					&webhooksV1EndpointsRetrieve,
					&webhooksV1EndpointsUpdate,
					&webhooksV1EndpointsList,
					&webhooksV1EndpointsDelete,
					&webhooksV1EndpointsRotateSecret,
					&webhooksV1EndpointsTest,
				},
			},
			{
				Name:     "webhooks:v1:deliveries",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhooksV1DeliveriesRetrieve,
					&webhooksV1DeliveriesList,
					&webhooksV1DeliveriesReplay,
				},
			},
			{
				Name:     "webhooks:v1:event-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhooksV1EventTypesList,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "casedev @manpages [-o casedev.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "casedev.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "casedev.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
