// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/CaseMark/casedev-cli/internal/apiquery"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
	"github.com/CaseMark/casedev-go"
	"github.com/CaseMark/casedev-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var vaultObjectsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves metadata for a specific document in a vault and generates a temporary\ndownload URL. The download URL expires after 1 hour for security. This endpoint\nalso updates the file size if it wasn't previously calculated.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
	},
	Action:          handleVaultObjectsRetrieve,
	HideHelpCommand: true,
}

var vaultObjectsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Update a document's filename, folder path, or metadata. Use this to rename files\nor organize them into virtual folders. The path is a folder, not a complete file\npath, and is stored separately from the filename.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[string]{
			Name:     "filename",
			Usage:    "New filename for the document (affects display name and downloads)",
			BodyPath: "filename",
		},
		&requestflag.Flag[any]{
			Name:     "metadata",
			Usage:    "Additional metadata to merge with existing metadata",
			BodyPath: "metadata",
		},
		&requestflag.Flag[*string]{
			Name:     "path",
			Usage:    "Folder path, excluding the filename, for hierarchy preservation (e.g., '/Discovery/Depositions'). Set to null or empty string to remove.",
			BodyPath: "path",
		},
	},
	Action:          handleVaultObjectsUpdate,
	HideHelpCommand: true,
}

var vaultObjectsList = cli.Command{
	Name:    "list",
	Usage:   "Retrieve the objects stored in a specific vault, oldest first, including\ndocument metadata, ingestion status, and processing statistics. Pass `limit` to\npage through large vaults: when `pagination.has_more` is true, the response is\nincomplete and `pagination.next_cursor` fetches the rest.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Opaque continuation cursor from `pagination.next_cursor` of the previous page. Must be replayed with the same API key scope and the same `query`, `file_origin` and `includeUnconfirmed` values that produced it.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[string]{
			Name:      "file-origin",
			Usage:     `JSON-encoded provenance object used as a partial match. For example, {"provider":"clio"} returns objects whose file_origin contains that value.`,
			QueryPath: "file_origin",
		},
		&requestflag.Flag[bool]{
			Name:      "include-totals",
			Usage:     "When `true`, adds `totals` covering every object matching the filters, not just this page. Request it once per filter change rather than on every page.",
			QueryPath: "include_totals",
		},
		&requestflag.Flag[bool]{
			Name:      "include-unconfirmed",
			Usage:     "Include placeholders for uploads that were never completed (awaiting_upload) or were cancelled (aborted). Excluded by default.",
			Default:   false,
			QueryPath: "includeUnconfirmed",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Objects per page (1-200). Omit to receive every object. Supplying a cursor without a limit uses 50.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "query",
			Usage:     "Case-insensitive substring match on the filename.",
			QueryPath: "query",
		},
	},
	Action:          handleVaultObjectsList,
	HideHelpCommand: true,
}

var vaultObjectsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Permanently deletes a document from the vault including all associated vectors,\nchunks, graph data, and the original file. This operation cannot be undone.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[string]{
			Name:      "force",
			Usage:     "Force delete a stuck document that is still in 'processing' state. Use this if a document got stuck during ingestion (e.g., OCR timeout).",
			QueryPath: "force",
		},
	},
	Action:          handleVaultObjectsDelete,
	HideHelpCommand: true,
}

var vaultObjectsAppend = requestflag.WithInnerFlags(cli.Command{
	Name:    "append",
	Usage:   "Merges one or more PDF vault objects onto the end of an existing PDF vault\nobject. Sync mode is the default and overwrites the target in place before\nreturning. Async mode returns 202 immediately and reports completion through\nvault.object.append webhooks. Optionally rewrites citation links in the original\ntarget into internal PDF jumps and adds back links on appended pages. The target\nobject’s ingestion state is not affected; appended pages are not searchable.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[[]string]{
			Name:     "append-object-id",
			Usage:    "Vault object IDs whose pages will be appended onto the target object, in order. Must not include the target object itself. Sync mode accepts at most 20; async mode accepts at most 1000.",
			Required: true,
			BodyPath: "appendObjectIds",
		},
		&requestflag.Flag[bool]{
			Name:     "back-links",
			Usage:    "Adds back links on appended pages",
			Default:  false,
			BodyPath: "backLinks",
		},
		&requestflag.Flag[string]{
			Name:     "back-links-text",
			Usage:    "Label text for the back link. Used only when backLinks is true and rendered centered at the bottom of each appended page.",
			Default:  "Back to Summary",
			BodyPath: "backLinksText",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "bates",
			Usage:    "Optional Bates stamping for appended source PDFs. Numbering is deterministic across appendObjectIds order and does not stamp the target report pages.",
			BodyPath: "bates",
		},
		&requestflag.Flag[string]{
			Name:     "client-reference",
			Usage:    "Caller-provided correlation value returned in async responses and webhooks.",
			BodyPath: "clientReference",
		},
		&requestflag.Flag[string]{
			Name:     "mode",
			Usage:    "Use async to return immediately and receive completion through vault.object.append webhooks.",
			Default:  "sync",
			BodyPath: "mode",
		},
		&requestflag.Flag[bool]{
			Name:     "rewrite-links",
			Usage:    "When true, rewrites links in the target object to internal PDF jumps when the URL contains exactly one appended object ID as a standalone query parameter value or decoded path segment.",
			Default:  false,
			BodyPath: "rewriteLinks",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleVaultObjectsAppend,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"bates": {
		&requestflag.InnerFlag[bool]{
			Name:       "bates.enabled",
			InnerField: "enabled",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "bates.pad-to",
			InnerField: "padTo",
		},
		&requestflag.InnerFlag[string]{
			Name:       "bates.prefix",
			InnerField: "prefix",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "bates.start",
			InnerField: "start",
		},
		&requestflag.InnerFlag[string]{
			Name:       "bates.suffix",
			InnerField: "suffix",
		},
	},
})

var vaultObjectsCreatePresignedURL = cli.Command{
	Name:    "create-presigned-url",
	Usage:   "Generate presigned URLs for direct S3 operations (GET, PUT, DELETE, HEAD) on\nvault objects. This allows secure, time-limited access to files without proxying\nthrough the API. Essential for large document uploads/downloads in legal\nworkflows.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[string]{
			Name:     "content-disposition",
			Usage:    "Content-Disposition the S3 response carries for GET (e.g. `attachment; filename=\"report.pdf\"`), so browsers save the file instead of opening it. GET only.",
			BodyPath: "contentDisposition",
		},
		&requestflag.Flag[string]{
			Name:     "content-type",
			Usage:    "Content type for PUT operations (optional, defaults to object's content type)",
			BodyPath: "contentType",
		},
		&requestflag.Flag[int64]{
			Name:     "expires-in",
			Usage:    "URL expiration time in seconds (1 minute to 7 days)",
			Default:  3600,
			BodyPath: "expiresIn",
		},
		&requestflag.Flag[string]{
			Name:     "operation",
			Usage:    "The S3 operation to generate URL for",
			Default:  "GET",
			BodyPath: "operation",
		},
		&requestflag.Flag[int64]{
			Name:     "size-bytes",
			Usage:    "File size in bytes (optional, max 5GB for single PUT uploads). When provided for PUT operations, enforces exact file size at S3 level.",
			BodyPath: "sizeBytes",
		},
		&requestflag.Flag[string]{
			Name:     "variant",
			Usage:    "Which file to sign for GET and HEAD. 'view' returns the PDF's fast-opening viewing copy when it has one, and the original otherwise. Use it only to display a PDF; downloads and exports should use the original.",
			Default:  "original",
			BodyPath: "variant",
		},
	},
	Action:          handleVaultObjectsCreatePresignedURL,
	HideHelpCommand: true,
}

var vaultObjectsDownload = cli.Command{
	Name:    "download",
	Usage:   "Downloads a file from a vault by redirecting to a short-lived presigned S3 URL.\nUseful for retrieving contracts, depositions, case files, and other legal\ndocuments stored in your vault. With format=pdf, a spreadsheet or presentation\ndownloads as its PDF version (see POST /vault/{id}/objects/{objectId}/pdf); a\nPDF downloads as usual.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[string]{
			Name:      "format",
			Usage:     "original (default) returns the file as uploaded. pdf returns a spreadsheet's PDF version, or a PDF as usual.",
			Default:   "original",
			QueryPath: "format",
		},
		&requestflag.Flag[string]{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "The file where the response contents will be stored. Use the value '-' to force output to stdout.",
		},
	},
	Action:          handleVaultObjectsDownload,
	HideHelpCommand: true,
}

var vaultObjectsGetChunks = cli.Command{
	Name:    "get-chunks",
	Usage:   "Retrieves full extracted chunk text for a processed vault object. Use this after\nsearch when a truncated preview is not enough and you need the exact chunk text\nor adjacent chunks for surrounding context such as tables, exhibit lists, or\nmulti-part passages.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[int64]{
			Name:      "end",
			Usage:     "The last chunk index to return (inclusive). If omitted, only the `start` chunk is returned. Ranges are limited to 10 chunks.",
			QueryPath: "end",
		},
		&requestflag.Flag[int64]{
			Name:      "start",
			Usage:     "The first chunk index to return (0-based). Defaults to 0.",
			Default:   0,
			QueryPath: "start",
		},
	},
	Action:          handleVaultObjectsGetChunks,
	HideHelpCommand: true,
}

var vaultObjectsGetOcrWords = cli.Command{
	Name:    "get-ocr-words",
	Usage:   "Retrieves word-level OCR bounding box data for a processed PDF document. Each\nword includes its text, normalized bounding box coordinates (0-1 range),\nconfidence score, and global word index. Use this data to highlight specific\ntext ranges in a PDF viewer based on word indices from search results.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Filter to a specific page number (1-indexed). If omitted, returns all pages.",
			QueryPath: "page",
		},
		&requestflag.Flag[int64]{
			Name:      "word-end",
			Usage:     "Filter to words ending at this index (inclusive). Useful for retrieving words for a specific chunk.",
			QueryPath: "wordEnd",
		},
		&requestflag.Flag[int64]{
			Name:      "word-start",
			Usage:     "Filter to words starting at this index (inclusive). Useful for retrieving words for a specific chunk.",
			QueryPath: "wordStart",
		},
	},
	Action:          handleVaultObjectsGetOcrWords,
	HideHelpCommand: true,
}

var vaultObjectsGetPages = cli.Command{
	Name:    "get-pages",
	Usage:   "Retrieves the raw text of a processed vault object split by page. The object\nmust have completed ingestion before pages can be retrieved — for PDFs this\nrequires the OCR pipeline to have finished writing the per-page sidecar, so\nfreshly uploaded PDFs return 400 with the current `ingestionStatus` until\nprocessing completes. For PDFs this returns the per-page OCR text. For plain\ntext files (txt, md, source code, court reporter transcripts) the text is split\nusing right-aligned page-number markers when present (preserving the original\ndocument numbering, including continuations like Volume 2 starting at page 234),\nfalling back to form-feed (\\f) page-break characters, and finally a single page\nif neither signal is present. Use the optional `start` and `end` query\nparameters to fetch a specific inclusive page range. Pages with no text are\nomitted.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[int64]{
			Name:      "end",
			Usage:     "Last page to return (inclusive, 1-indexed). If omitted, returns through the last page with text.",
			QueryPath: "end",
		},
		&requestflag.Flag[int64]{
			Name:      "start",
			Usage:     "First page to return (inclusive, 1-indexed). If omitted, starts at the first page with text.",
			QueryPath: "start",
		},
	},
	Action:          handleVaultObjectsGetPages,
	HideHelpCommand: true,
}

var vaultObjectsGetText = cli.Command{
	Name:    "get-text",
	Usage:   "Retrieves the full extracted text content from a processed vault object,\npage-numbered (--- Page N --- markers) when the source document is paginated.\nUseful for document review, analysis, or export. The object must have completed\nprocessing before text can be retrieved.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
	},
	Action:          handleVaultObjectsGetText,
	HideHelpCommand: true,
}

var vaultObjectsMerge = requestflag.WithInnerFlags(cli.Command{
	Name:    "merge",
	Usage:   "Starts an asynchronous merge that creates a new PDF vault object. Source objects\nare unchanged. Missing searchable PDF renditions are generated on demand before\ncombining. Completion is reported through vault.object.merge webhooks.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "filename",
			Usage:    "Output PDF filename",
			Required: true,
			BodyPath: "filename",
		},
		&requestflag.Flag[[]string]{
			Name:     "source-object-id",
			Usage:    "Source object IDs in output order",
			Required: true,
			BodyPath: "sourceObjectIds",
		},
		&requestflag.Flag[string]{
			Name:     "source-rendition",
			Usage:    `Allowed values: "original", "searchable_pdf".`,
			Default:  "searchable_pdf",
			Required: true,
			BodyPath: "sourceRendition",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			Required:   true,
			HeaderPath: "Idempotency-Key",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "bates",
			BodyPath: "bates",
		},
		&requestflag.Flag[string]{
			Name:     "client-reference",
			BodyPath: "clientReference",
		},
	},
	Action:          handleVaultObjectsMerge,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"bates": {
		&requestflag.InnerFlag[int64]{
			Name:       "bates.pad-to",
			InnerField: "padTo",
		},
		&requestflag.InnerFlag[string]{
			Name:       "bates.prefix",
			InnerField: "prefix",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "bates.start",
			InnerField: "start",
		},
		&requestflag.InnerFlag[string]{
			Name:       "bates.suffix",
			InnerField: "suffix",
		},
	},
})

var vaultObjectsMove = cli.Command{
	Name:    "move",
	Usage:   "Copies storage and search data without downloading the file through the client.\nMoves preserve object IDs; copies return new IDs. Extracted ZIP children travel\nwith their parent. Retry failed objects with the same Idempotency-Key;\nsuccessful objects are replayed without transfer. Object ID order does not\naffect the key.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "destination-vault-id",
			Required: true,
			BodyPath: "destinationVaultId",
		},
		&requestflag.Flag[string]{
			Name:     "mode",
			Usage:    `Allowed values: "move", "copy".`,
			Required: true,
			BodyPath: "mode",
		},
		&requestflag.Flag[[]string]{
			Name:     "object-id",
			Required: true,
			BodyPath: "objectIds",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			Required:   true,
			HeaderPath: "Idempotency-Key",
		},
		&requestflag.Flag[*string]{
			Name:     "path",
			BodyPath: "path",
		},
	},
	Action:          handleVaultObjectsMove,
	HideHelpCommand: true,
}

var vaultObjectsOrganize = requestflag.WithInnerFlags(cli.Command{
	Name:    "organize",
	Usage:   "Atomically moves up to 500 files to a folder. Authoritative transcription\nresults follow source media. Selecting a transcription result requires selecting\nits source media too. Source and destination folders remain durable even when\nempty. Metadata only; requires vault-wide write access and vault ownership.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "object-id",
			BodyPath: "objectIds",
		},
		&requestflag.Flag[string]{
			Name:     "path",
			BodyPath: "path",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "expected-paths",
			Usage:    "Optional current folder preconditions for the supplied object IDs only. Automatically included transcription results do not require entries; supplied result entries are checked.",
			BodyPath: "expectedPaths",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "move",
			Usage:    "Restore confirmed move receipts with optimistic concurrency checks. Include every receipt for each media/transcription family. Cannot combine with objectIds or path.",
			BodyPath: "moves",
		},
	},
	Action:          handleVaultObjectsOrganize,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"move": {
		&requestflag.InnerFlag[string]{
			Name:       "move.id",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "move.expected-path",
			InnerField: "expectedPath",
		},
		&requestflag.InnerFlag[string]{
			Name:       "move.path",
			InnerField: "path",
		},
	},
})

var vaultObjectsToPdf = cli.Command{
	Name:    "to-pdf",
	Usage:   "Starts making the PDF version of a spreadsheet (.xlsx, .xlsm, .xlsb, .xls, .ods,\n.numbers, .csv, .tsv), presentation (.pptx, .pptm, .ppt, .odp) or Word document\n(.docx, .docm, .doc, .rtf, .odt). Spreadsheets and presentations get one\nautomatically when ingested. Word documents get one only on request. You can\nalso request a PDF for objects stored without ingestion. Use force=true to\nremake a completed PDF. Each visible sheet prints on landscape Letter at 100%\nscale, down the rows and then across the columns, with no repeated header rows.\nHidden sheets, rows and columns are left out and listed. A presentation prints\none page per visible slide at the slide's own size, without speaker notes.\nHidden slides are left out, and `sheets` is empty. A Word document prints every\npage at its own page size, without comments. Its `sheets` list is empty and\nnothing is skipped. The PDF is a copy. The object, its text and its search index\nare unchanged. Completion is reported through vault.object.pdf.completed or\nvault.object.pdf.failed. Download it with GET\n/vault/{id}/objects/{objectId}/download?format=pdf.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "object-id",
			Required:  true,
			PathParam: "objectId",
		},
		&requestflag.Flag[bool]{
			Name:      "force",
			Usage:     "Make the PDF version again even when one is ready",
			Default:   false,
			QueryPath: "force",
		},
	},
	Action:          handleVaultObjectsToPdf,
	HideHelpCommand: true,
}

func handleVaultObjectsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Get(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects retrieve",
		Transform:      transform,
	})
}

func handleVaultObjectsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Update(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects update",
		Transform:      transform,
	})
}

func handleVaultObjectsList(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomcasemarkcasedevgo.VaultObjectListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.List(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects list",
		Transform:      transform,
	})
}

func handleVaultObjectsDelete(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Delete(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects delete",
		Transform:      transform,
	})
}

func handleVaultObjectsAppend(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectAppendParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Append(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects append",
		Transform:      transform,
	})
}

func handleVaultObjectsCreatePresignedURL(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectNewPresignedURLParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.NewPresignedURL(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects create-presigned-url",
		Transform:      transform,
	})
}

func handleVaultObjectsDownload(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectDownloadParams{}

	response, err := client.Vault.Objects.Download(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}
	message, err := writeBinaryResponse(response, os.Stdout, cmd.String("output"))
	if message != "" {
		fmt.Println(message)
	}
	return err
}

func handleVaultObjectsGetChunks(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectGetChunksParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.GetChunks(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects get-chunks",
		Transform:      transform,
	})
}

func handleVaultObjectsGetOcrWords(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectGetOcrWordsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.GetOcrWords(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects get-ocr-words",
		Transform:      transform,
	})
}

func handleVaultObjectsGetPages(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectGetPagesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.GetPages(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects get-pages",
		Transform:      transform,
	})
}

func handleVaultObjectsGetText(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.GetText(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects get-text",
		Transform:      transform,
	})
}

func handleVaultObjectsMerge(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomcasemarkcasedevgo.VaultObjectMergeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Merge(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects merge",
		Transform:      transform,
	})
}

func handleVaultObjectsMove(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomcasemarkcasedevgo.VaultObjectMoveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Move(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects move",
		Transform:      transform,
	})
}

func handleVaultObjectsOrganize(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomcasemarkcasedevgo.VaultObjectOrganizeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Objects.Organize(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "vault:objects organize",
		Transform:      transform,
	})
}

func handleVaultObjectsToPdf(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("object-id") && len(unusedArgs) > 0 {
		cmd.Set("object-id", unusedArgs[0])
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

	params := githubcomcasemarkcasedevgo.VaultObjectToPdfParams{}

	return client.Vault.Objects.ToPdf(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("object-id").(string),
		params,
		options...,
	)
}
