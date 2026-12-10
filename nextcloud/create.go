package nextcloud

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/baseline"
	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createNextcloudDescribe = `Save the configuration for a new Nextcloud instance.

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server. The current server is the default.
Run 'gdt deploy nextcloud <fqdn>' to deploy the saved instance.

Homepage ...: https://nextcloud.com/de/
Docker .....: https://hub.docker.com/_/nextcloud
Docker .....: https://github.com/docker-library/docs/blob/master/nextcloud/README.md
Installation: https://docs.nextcloud.com/server/35/developer_manual/
`

func CreateNextcloudCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nextcloud <host> <domain>",
		Short: "Create a new Nextcloud instance",
		Long:  createNextcloudDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createNextcloudRun(lyt, cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, _ := resource.GetOrganization(true)
	if org == nil {
		// Provide reasonable defaults to prevent panic attacks.
		org = &resource.Organization{
			Origin:   protocol.DefaultOrigin,
			Language: protocol.DefaultLanguage,
			Region:   protocol.DefaultRegion,
			HelpFQDN: protocol.MakeFQDN(resource.DefaultMailHost, protocol.DefaultOrigin),
		}
	}

	Server.StringAdd(cmd, org.HelpFQDN)
	cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	Short.StringAdd(cmd, "")

	Admin.StringAdd(cmd, "admin")

	version := baseline.DefaultVersion("nextcloud")
	Version.StringAdd(cmd, version)
	baseline.AddVersionOptions(cmd, "nextcloud", version)

	SubDir.StringAdd(cmd, "")
	Password.StringAdd(cmd, "")
	Instance.StringAdd(cmd, "")
	Salt.StringAdd(cmd, "")
	Secret.StringAdd(cmd, "")

	Language.StringAdd(cmd, org.Language)
	Region.StringAdd(cmd, org.Region)

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createNextcloudRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if len(org.Servers) == 0 {
		return fmt.Errorf("there is no server yet - check 'gdt create server'")
	}

	host, domain, err := resource.ValidateArgsFQDN(args)
	if err != nil {
		return err
	}
	fqdn := protocol.MakeFQDN(host, domain)

	nxt := resource.Nextcloud{
		Apps:    []string{},
		Folders: []string{},
	}

	if _, _, err := org.FindNextcloud(fqdn); err == nil {
		return fmt.Errorf("Nextcloud %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	// Determine the server to host this instance.
	defaultServer := ""
	if srv, err := org.LoadCurrentServer(); err == nil {
		defaultServer = srv.FQDN()
	}
	Server.StringCreate(cmd, &nxt.ServerFQDN, defaultServer, &createErr)
	srv, _, err := org.FindServer(nxt.ServerFQDN)
	if err != nil {
		createErr = err
	} else {
		nxt.AppHeader = srv.NewAppHeader(host, domain)
		nxt.Port = srv.FindUnusedPort()
	}

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	Short.StringCreate(cmd, &nxt.V_Short, defaultShort, &createErr)

	Admin.StringCreate(cmd, &nxt.Admin, "admin", &createErr)

	if createErr == nil {
		version := baseline.DefaultVersion("nextcloud")
		Version.StringCreate(cmd, &nxt.Version, version, &createErr)
		if _, _, err := baseline.FindRelease("nextcloud", nxt.Version); err != nil {
			createErr = err
		}
	}

	SubDir.StringCreate(cmd, &nxt.SubDir, "", &createErr)
	Password.StringCreate(cmd, &nxt.Password, protocol.CreatePassword(20), &createErr)
	Instance.StringCreate(cmd, &nxt.Instance, resource.CreateInstanceID(), &createErr)
	Salt.StringCreate(cmd, &nxt.Salt, protocol.CreatePassword(32), &createErr)
	Secret.StringCreate(cmd, &nxt.Secret, protocol.CreatePassword(64), &createErr)

	Language.StringCreate(cmd, &nxt.Language, org.Language, &createErr)
	Region.StringCreate(cmd, &nxt.Region, org.Region, &createErr)

	Provider.StringCreate(cmd, &nxt.Provider, org.Provider, &createErr)

	nxt.AdminPassword = protocol.CreatePassword(24)
	if createErr != nil {
		return createErr
	}

	if nxt.V_Short == "" {
		if domain == org.Origin {
			nxt.V_Short = host
		} else {
			nxt.V_Short = fqdn
		}
	}
	nxt.Short = resource.ValidateShort(nxt.V_Short)

	candidate := *org
	candidate.Nextclouds = slices.Concat(org.Nextclouds, []resource.Nextcloud{nxt})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating Nextcloud %q", fqdn))
	ui.Print(ui.String())

	org.Nextclouds = candidate.Nextclouds
	sort.Slice(org.Nextclouds, func(i, j int) bool {
		return org.Nextclouds[i].FQDN() < org.Nextclouds[j].FQDN()
	})

	if err := org.SaveOrganizationForServer(srv.FQDN()); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Nextcloud %q has been created", nxt.FQDN()))

	return nil
}

func CreateUserCommand() *cobra.Command {
	var initialPassword string
	var displayName string
	var email string
	cmd := &cobra.Command{
		Use:               "nextcloud:user <fqdn> <name>",
		Short:             "create a Nextcloud user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud user name")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return createUserRun(cmd, args, displayName, email, initialPassword)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	cmd.Flags().StringVar(&displayName, "display-name", "", "initial display name")
	cmd.Flags().StringVar(&email, "email", "", "initial email address")
	cmd.Flags().StringVar(&initialPassword, "password", "", "initial password (generates a three-word passphrase if omitted)")
	return cmd
}

func createUserRun(cmd *cobra.Command, args []string, displayName, email, initialPassword string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	login := args[1]
	if login == nxt.Admin {
		return fmt.Errorf("Nextcloud user %q is the initial administrator", login)
	}
	if userIndex(nxt, login) >= 0 {
		return fmt.Errorf("Nextcloud user %q already exists", login)
	}
	updated := *nxt
	user := protocol.NextcloudUser{Login: login}
	if cmd.Flags().Changed("display-name") {
		user.DisplayName = strings.TrimSpace(displayName)
	}
	if cmd.Flags().Changed("email") {
		address, err := normalizeUserEmail(email)
		if err != nil {
			return err
		}
		user.Email = address
	}
	if !cmd.Flags().Changed("password") {
		initialPassword = protocol.CreatePassphrase(3)
	} else if initialPassword == "" {
		return fmt.Errorf("password must not be empty")
	}
	user.InitialPassword = initialPassword
	updated.Users = append(slices.Clone(nxt.Users), user)
	slices.SortFunc(updated.Users, func(a, b protocol.NextcloudUser) int { return strings.Compare(a.Login, b.Login) })
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud user configuration for ")
}

func CreateGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:group <fqdn> <name>",
		Short:             "create a Nextcloud group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func createGroupRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if groupIndex(nxt, name) >= 0 {
		return fmt.Errorf("Nextcloud group %q already exists", name)
	}
	updated := *nxt
	updated.Groups = append(slices.Clone(nxt.Groups), protocol.NextcloudGroup{Name: name})
	slices.SortFunc(updated.Groups, func(a, b protocol.NextcloudGroup) int { return strings.Compare(a.Name, b.Name) })
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud group configuration for ")
}

func CreateAppCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:app <fqdn> <name>",
		Short:             "create a Nextcloud app entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud app ID")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createAppRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func createAppRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if slices.Index(nxt.Apps, name) >= 0 {
		return fmt.Errorf("Nextcloud app %q already exists", name)
	}
	updated := *nxt
	updated.Apps = append(slices.Clone(nxt.Apps), name)
	slices.Sort(updated.Apps)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud app configuration for ")
}

func CreateFolderCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "nextcloud:folder <fqdn> <name>",
		Short:             "create a Nextcloud folder entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud folder name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createFolderRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	return cmd
}

func createFolderRun(args []string) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if slices.Index(nxt.Folders, name) >= 0 {
		return fmt.Errorf("Nextcloud folder %q already exists", name)
	}
	updated := *nxt
	updated.Folders = append(slices.Clone(nxt.Folders), name)
	slices.Sort(updated.Folders)
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud folder configuration for ")
}

func CreateGrantCommand() *cobra.Command {
	var write bool
	var share bool
	var deleteFiles bool
	cmd := &cobra.Command{
		Use:               "nextcloud:grant <fqdn> <folder> <group>",
		Short:             "create a Nextcloud grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Nextcloud grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createGrantRun(args, write, share, deleteFiles)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteNextclouds
	}
	cmd.Flags().BoolVar(&write, "write", false, "allow writing on first grant")
	cmd.Flags().BoolVar(&share, "share", false, "allow sharing on first grant")
	cmd.Flags().BoolVar(&deleteFiles, "allow-delete", false, "allow deleting files on first grant")
	return cmd
}

func createGrantRun(args []string, write, share, deleteFiles bool) error {
	org, nxt, err := findNextcloud(args[0])
	if err != nil {
		return err
	}
	folder, group := args[1], args[2]
	if grantIndex(nxt, folder, group) >= 0 {
		return fmt.Errorf("Nextcloud grant %q already exists", group+" -> "+folder)
	}
	updated := *nxt
	if !slices.Contains(nxt.Folders, folder) {
		return fmt.Errorf("could not find Nextcloud folder %q in the local configuration", folder)
	}
	if groupIndex(nxt, group) < 0 {
		return fmt.Errorf("could not find Nextcloud group %q in the local configuration", group)
	}
	updated.Grants = append(slices.Clone(nxt.Grants), protocol.NextcloudGrant{Folder: folder, Group: group, Write: write, Share: share, Delete: deleteFiles})
	slices.SortFunc(updated.Grants, func(a, b protocol.NextcloudGrant) int {
		if order := strings.Compare(a.Folder, b.Folder); order != 0 {
			return order
		}
		return strings.Compare(a.Group, b.Group)
	})
	return saveNextcloudResources(org, nxt, updated, "Saved Nextcloud grant configuration for ")
}
