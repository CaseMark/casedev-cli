// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/CaseMark/casedev-cli/internal/apiquery"
	"github.com/CaseMark/casedev-cli/internal/requestflag"
	"github.com/CaseMark/casedev-go"
	"github.com/CaseMark/casedev-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var vaultZipsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Starts an asynchronous zip of vault objects at the paths you choose, for\ndownloading many files at once. Files are stored without compression; zips over\n4 GB use ZIP64. Completion is reported through vault.zip webhooks. When\ncompleted, GET /vault/{id}/zips/{zipId} returns a download URL until the zip\nexpires, 7 days after it was made. A zip is never a vault object and is not\nindexed.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "entry",
			Usage:    "Objects to include, in zip order. At most 100 GiB in total.",
			Required: true,
			BodyPath: "entries",
		},
		&requestflag.Flag[string]{
			Name:     "filename",
			Usage:    `Download name for the zip. ".zip" is added if missing.`,
			Required: true,
			BodyPath: "filename",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			Required:   true,
			HeaderPath: "Idempotency-Key",
		},
		&requestflag.Flag[string]{
			Name:     "client-reference",
			Usage:    "Your own reference, echoed in responses and webhooks.",
			BodyPath: "clientReference",
		},
	},
	Action:          handleVaultZipsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"entry": {
		&requestflag.InnerFlag[string]{
			Name:       "entry.object-id",
			InnerField: "objectId",
		},
		&requestflag.InnerFlag[string]{
			Name:       "entry.path",
			Usage:      `Path inside the zip, such as "Exhibits/Exhibit 1.pdf". Relative, unique ignoring case, without "." or ".." segments.`,
			InnerField: "path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "entry.vault-id",
			Usage:      "Vault holding the object, when it is another vault of your organization. Defaults to this vault. The zip is stored, signed and reported under this vault.",
			InnerField: "vaultId",
		},
	},
})

var vaultZipsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns the status of a zip. A completed zip includes its size, SHA-256 and a\ndownload URL that saves the file under its name. The URL is valid for 15\nminutes; call again for a fresh one. After expiresAt the zip is deleted and its\nstatus is expired.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "zip-id",
			Required:  true,
			PathParam: "zipId",
		},
	},
	Action:          handleVaultZipsRetrieve,
	HideHelpCommand: true,
}

func handleVaultZipsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomcasemarkcasedevgo.VaultZipNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Vault.Zips.New(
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
		Title:          "vault:zips create",
		Transform:      transform,
	})
}

func handleVaultZipsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := githubcomcasemarkcasedevgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("zip-id") && len(unusedArgs) > 0 {
		cmd.Set("zip-id", unusedArgs[0])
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
	_, err = client.Vault.Zips.Get(
		ctx,
		cmd.Value("id").(string),
		cmd.Value("zip-id").(string),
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
		Title:          "vault:zips retrieve",
		Transform:      transform,
	})
}
