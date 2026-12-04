package deploy

import (
	"context"
	"fmt"
	"slices"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const deployLDAPDescribe = `Synchronize application users and groups with OpenLDAP.

The command prepares Caddy first and applies the organization's LDAP
configuration on the current server.`

func DeployLDAPCmd(dctx *DeployContext) *cobra.Command {
	return &cobra.Command{
		Use:   "05-ldap",
		Short: "Deploy LDAP incl. users and groups",
		Long:  deployLDAPDescribe,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployLDAPRun(cmd.Context(), dctx, true)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
}

func deployLDAPRun(ctx context.Context, dctx *DeployContext, finish bool) error {
	if err := deployCaddyRun(ctx, dctx, false); err != nil {
		return err
	}

	if ui.Dry() {
		ui.DryShow("deploying LDAP")
		return nil
	}
	if err := syncLDAP(ctx, dctx); err != nil {
		return err
	}
	if finish {
		return restartServices(ctx, dctx)
	}
	return nil
}

func syncLDAP(ctx context.Context, dctx *DeployContext) error {
	org := dctx.Organization
	users := slices.Clone(org.AppUsers)
	changed := false
	for index := range users {
		updated, err := users[index].EnsurePswdHash()
		if err != nil {
			return fmt.Errorf("prepare LDAP credentials for %q: %w", users[index].Login, err)
		}
		changed = changed || updated
	}
	if changed {
		candidate := *org
		candidate.AppUsers = users
		if err := candidate.SaveOrganization(); err != nil {
			return fmt.Errorf("save LDAP password hashes: %w", err)
		}
		org.AppUsers = users
	}

	ldap := app.LDAP{
		BaseDN:   org.BaseDN(),
		Password: org.AppPassword,
	}

	for _, appUser := range users {
		usr := app.User{
			Login:     appUser.Login,
			FirstName: appUser.FirstName,
			LastName:  appUser.LastName,
			Email:     appUser.Email,
			PswdHash:  "{ARGON2}" + appUser.PswdHash,
		}
		ldap.Users = append(ldap.Users, usr)
	}

	for _, appGroup := range org.AppGroups {
		grp := app.Group{
			Name:    appGroup.Name,
			Members: appGroup.Members,
		}
		ldap.Groups = append(ldap.Groups, grp)
	}

	_, err := Send(ctx, dctx, &protocol.Request{LDAP: &ldap})
	return err
}
