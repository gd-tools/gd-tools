package seafile

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createSeafileDescribe = `Save the configuration for a new Seafile instance.

Provide the hostname and domain as separate arguments.
Use --server to select the hosting server. The current server is the default.
`

func CreateSeafileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seafile <host> <domain>",
		Short: "Create a new Seafile instance",
		Long:  createSeafileDescribe,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createSeafileRun(cmd, args)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	org, _ := resource.GetOrganization(true)
	if org == nil {
		// Provide help defaults when no organization is loaded.
		org = &resource.Organization{
			Origin:   protocol.DefaultOrigin,
			Language: protocol.DefaultLanguage,
			Region:   protocol.DefaultRegion,
			HelpFQDN: protocol.MakeFQDN(resource.DefaultMailHost, protocol.DefaultOrigin),
		}
	}

	serverFlag.StringAdd(cmd, org.HelpFQDN)
	cmd.RegisterFlagCompletionFunc("server", org.CompleteServers)

	shortFlag.StringAdd(cmd, "")

	adminFlag.StringAdd(cmd, "")

	versionFlag.StringAdd(cmd, resource.SeafileVersion)
	cmd.RegisterFlagCompletionFunc("version", cobra.FixedCompletions([]string{resource.SeafileVersion}, cobra.ShellCompDirectiveNoFileComp))

	languageFlag.StringAdd(cmd, cmp.Or(org.Language, protocol.DefaultLanguage))
	regionFlag.StringAdd(cmd, cmp.Or(org.Region, protocol.DefaultRegion))

	providerFlag.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createSeafileRun(cmd *cobra.Command, args []string) error {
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

	sea := resource.Seafile{
		Libraries: []string{},
	}

	if _, _, err := org.FindSeafile(fqdn); err == nil {
		return fmt.Errorf("Seafile %q exists already", fqdn)
	}

	var createErr error
	ui.Reset()

	// Determine the server to host this instance.
	defaultServer := ""
	if srv, err := org.LoadCurrentServer(); err == nil {
		defaultServer = srv.FQDN()
	}
	serverFlag.StringCreate(cmd, &sea.ServerFQDN, defaultServer, &createErr)
	if createErr != nil {
		return createErr
	}
	srv, _, err := org.FindServer(sea.ServerFQDN)
	if err != nil {
		return err
	}
	sea.AppHeader = srv.NewAppHeader(host, domain)

	defaultShort := resource.MakeShort(fqdn)
	if domain == org.Origin {
		defaultShort = host
	}
	shortFlag.StringCreate(cmd, &sea.V_Short, defaultShort, &createErr)

	adminFlag.StringCreate(cmd, &sea.Admin, org.AdminEmail(), &createErr)
	versionFlag.StringCreate(cmd, &sea.Version, resource.SeafileVersion, &createErr)

	languageFlag.StringCreate(cmd, &sea.Language, cmp.Or(org.Language, protocol.DefaultLanguage), &createErr)
	regionFlag.StringCreate(cmd, &sea.Region, cmp.Or(org.Region, protocol.DefaultRegion), &createErr)

	providerFlag.StringCreate(cmd, &sea.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	if err := resource.ValidatePort("port", &sea.Port); err != nil {
		return err
	}
	sea.AdminPassword = protocol.CreatePassword(24)

	if sea.V_Short == "" {
		if domain == org.Origin {
			sea.V_Short = host
		} else {
			sea.V_Short = fqdn
		}
	}
	sea.Short = resource.ValidateShort(sea.V_Short)

	candidate := *org
	candidate.Seafiles = slices.Concat(org.Seafiles, []resource.Seafile{sea})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	ui.Verified(fmt.Sprintf("hosting server is %s", srv.FQDN()))
	ui.Action(fmt.Sprintf("creating Seafile %q", fqdn))
	ui.Print(ui.String())

	if err := org.SaveSeafiles(candidate.Seafiles); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("Seafile %q has been created", sea.FQDN()))

	return nil
}

func CreateUserCommand() *cobra.Command {
	var initialPassword string
	var displayName string
	cmd := &cobra.Command{
		Use:               "seafile:user <fqdn> <email>",
		Short:             "create a Seafile user entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			if err := validateResourceNames(args, "Seafile user name"); err != nil {
				return err
			}
			return resource.ValidateEmailAddress("login", &args[1])
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return createUserRun(cmd, args, displayName, initialPassword)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}
	cmd.Flags().StringVar(&displayName, "display-name", "", "initial display name")
	cmd.Flags().StringVar(&initialPassword, "password", "", "initial password (generates a three-word passphrase if omitted)")
	return cmd
}

func createUserRun(cmd *cobra.Command, args []string, displayName, initialPassword string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	login := args[1]
	if login == sea.Admin {
		return fmt.Errorf("Seafile user %q is the initial administrator", login)
	}
	if userIndex(sea, login) >= 0 {
		return fmt.Errorf("Seafile user %q already exists", login)
	}
	updated := *sea
	user := resource.SeafileUser{Login: login}
	if cmd.Flags().Changed("display-name") {
		user.DisplayName = strings.TrimSpace(displayName)
	}
	if !cmd.Flags().Changed("password") {
		initialPassword = protocol.CreatePassphrase(3)
	} else if initialPassword == "" {
		return fmt.Errorf("password must not be empty")
	}
	user.InitialPassword = initialPassword
	updated.Users = append(slices.Clone(sea.Users), user)
	slices.SortFunc(updated.Users, func(a, b resource.SeafileUser) int { return strings.Compare(a.Login, b.Login) })
	return saveSeafileResources(org, sea, updated, "Saved Seafile user configuration for ")
}

func CreateGroupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:group <fqdn> <name>",
		Short:             "create a Seafile group entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile group name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createGroupRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}
	return cmd
}

func createGroupRun(args []string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if groupIndex(sea, name) >= 0 {
		return fmt.Errorf("Seafile group %q already exists", name)
	}
	updated := *sea
	updated.Groups = append(slices.Clone(sea.Groups), resource.SeafileGroup{Name: name})
	slices.SortFunc(updated.Groups, func(a, b resource.SeafileGroup) int { return strings.Compare(a.Name, b.Name) })
	return saveSeafileResources(org, sea, updated, "Saved Seafile group configuration for ")
}

func CreateLibraryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "seafile:library <fqdn> <name>",
		Short:             "create a Seafile library entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(2)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile library name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createLibraryRun(args)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = org.CompleteSeafiles
	}
	return cmd
}

func createLibraryRun(args []string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	name := args[1]
	if slices.Index(sea.Libraries, name) >= 0 {
		return fmt.Errorf("Seafile library %q already exists", name)
	}
	updated := *sea
	updated.Libraries = append(slices.Clone(sea.Libraries), name)
	slices.Sort(updated.Libraries)
	return saveSeafileResources(org, sea, updated, "Saved Seafile library configuration for ")
}

func CreateGrantCommand() *cobra.Command {
	var permissionFlag string
	cmd := &cobra.Command{
		Use:               "seafile:grant <fqdn> <library> <group>",
		Short:             "create a Seafile grant entry in the local configuration",
		Long:              resourceDescription,
		ValidArgsFunction: cobra.NoFileCompletions,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			return validateResourceNames(args, "Seafile grant name")
		},
		RunE: func(_ *cobra.Command, args []string) error {
			return createGrantRun(args, permissionFlag)
		},
	}
	if org := resource.GetCurrentOrganization(); org != nil {
		cmd.ValidArgsFunction = completeNewGrant(org)
	}
	cmd.Flags().StringVar(&permissionFlag, "permission", string(resource.SeafileRead), "library permission (r or rw)")
	cmd.RegisterFlagCompletionFunc("permission", cobra.FixedCompletions([]string{string(resource.SeafileRead), string(resource.SeafileReadWrite)}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func createGrantRun(args []string, permissionFlag string) error {
	org, sea, err := findSeafile(args[0])
	if err != nil {
		return err
	}
	library, group := args[1], args[2]
	if grantIndex(sea, library, group) >= 0 {
		return fmt.Errorf("Seafile grant %q already exists", group+" -> "+library)
	}
	updated := *sea
	permission := resource.SeafilePermission(permissionFlag)
	if permission != resource.SeafileRead && permission != resource.SeafileReadWrite {
		return fmt.Errorf("invalid Seafile permission %q, expected r or rw", permission)
	}
	if !slices.Contains(sea.Libraries, library) {
		return fmt.Errorf("could not find Seafile library %q in the local configuration", library)
	}
	if groupIndex(sea, group) < 0 {
		return fmt.Errorf("could not find Seafile group %q in the local configuration", group)
	}
	updated.Grants = append(slices.Clone(sea.Grants), resource.SeafileGrant{Library: library, Group: group, Permission: permission})
	slices.SortFunc(updated.Grants, func(a, b resource.SeafileGrant) int {
		if order := strings.Compare(a.Library, b.Library); order != 0 {
			return order
		}
		return strings.Compare(a.Group, b.Group)
	})
	return saveSeafileResources(org, sea, updated, "Saved Seafile grant configuration for ")
}
