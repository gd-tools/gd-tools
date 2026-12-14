package domain

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/gd-tools/gd-tools/dns"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const createDomainDescribe = `Initialize a new email domain.

Creates the initial configuration for an email domain.
Does not modify the production server or DNS (yet).

Each domain gets a protected Selfcare administrator (admin@<domain> by
default) with the aliases postmaster@<domain> and abuse@<domain>.
The primary domain also provides a shared relay@<origin> account for sending
emails from all applications.`

func CreateDomainCommand(lyt *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domain <name>",
		Short: "Create a new email domain",
		Long:  createDomainDescribe,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createDomainRun(lyt, cmd, args)
		},
	}

	org, _ := resource.GetOrganization(true)
	if org != nil {
		cmd.ValidArgsFunction = org.CompleteDomains
	} else {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
		org = &resource.Organization{}
	}

	DisplayName.StringAdd(cmd, org.DisplayName)
	ImprintURL.StringAdd(cmd, org.ImprintURL)
	PrivacyURL.StringAdd(cmd, org.PrivacyURL)
	LogoFile.StringAdd(cmd, org.LogoFile)
	Favicon.StringAdd(cmd, "")

	V_Short.StringAdd(cmd, "")

	AdminName.StringAdd(cmd, resource.DefaultDomainAdmin)
	AdminLocal.StringAdd(cmd, resource.DefaultDomainLocal)
	AdminPswd.StringAdd(cmd, "")

	DMARC.StringAdd(cmd, resource.DefaultDMARC)
	CAA.StringAdd(cmd, resource.DefaultCAA)
	MX.StringAdd(cmd, "10:"+org.MailFQDN())
	SPF.StringAdd(cmd, "")
	V_DKIM.StringAdd(cmd, resource.DefaultSelector)
	Smtp2go.BoolAdd(cmd, false)
	Legacy.BoolAdd(cmd, false)
	Alias.StringAdd(cmd, "")

	Provider.StringAdd(cmd, org.Provider)
	dns.AddProviderOptions(cmd)

	return cmd
}

func createDomainRun(_ *layout.Layout, cmd *cobra.Command, args []string) error {
	org, err := resource.GetOrganization(true)
	if err != nil {
		return err
	}

	if org.MailServer == nil {
		return fmt.Errorf("no mail server - check 'gdt create server'")
	}
	srv := org.MailServer

	name := args[0]
	if err := resource.ValidateDomainName(&name); err != nil {
		return err
	}

	for _, exist := range org.Domains {
		if name == exist.DomName {
			return fmt.Errorf("domain %q exists already", name)
		}
	}

	now := time.Now().Unix()
	dom := resource.Domain{
		CreatedAt: now,
		UpdatedAt: now,
		DomName:   name,
	}

	var createErr error
	ui.Reset()

	DisplayName.StringCreate(cmd, &dom.DisplayName, org.DisplayName, &createErr)
	ImprintURL.StringCreate(cmd, &dom.ImprintURL, org.ImprintURL, &createErr)
	PrivacyURL.StringCreate(cmd, &dom.PrivacyURL, org.PrivacyURL, &createErr)
	LogoFile.StringCreate(cmd, &dom.LogoFile, org.LogoFile, &createErr)
	Favicon.StringCreate(cmd, &dom.Favicon, "", &createErr)

	shortDefault := resource.MakeShort(name)
	if dom.DomName == org.Origin {
		shortDefault = ""
	}
	V_Short.StringCreate(cmd, &dom.V_Short, shortDefault, &createErr)

	AdminName.StringCreate(cmd, &dom.AdminName, resource.DefaultDomainAdmin, &createErr)
	AdminLocal.StringCreate(cmd, &dom.AdminLocal, resource.DefaultDomainLocal, &createErr)
	AdminPswd.StringCreate(cmd, &dom.AdminPswd, org.AdminPswd, &createErr)

	DMARC.StringCreate(cmd, &dom.DMARC, resource.DefaultDMARC, &createErr)
	CAA.StringCreate(cmd, &dom.CAA, resource.DefaultCAA, &createErr)
	MX.StringCreate(cmd, &dom.MX, "10:"+org.MailFQDN(), &createErr)
	SPF.StringCreate(cmd, &dom.Includes, "", &createErr)
	V_DKIM.StringCreate(cmd, &dom.V_DKIM, resource.DefaultSelector, &createErr)
	Smtp2go.BoolCreate(cmd, &dom.Smtp2go, &createErr)
	Legacy.BoolCreate(cmd, &dom.Legacy, &createErr)
	Alias.StringCreate(cmd, &dom.Alias, "", &createErr)

	Provider.StringCreate(cmd, &dom.Provider, org.Provider, &createErr)

	if createErr != nil {
		return createErr
	}

	shortName := resource.MakeShort(dom.V_Short)
	if dom.V_Short != "" {
		dom.Webmail.Short = shortName + "-webmail"
	} else if dom.DomName == org.Origin {
		dom.Webmail.Short = "webmail"
	} else {
		dom.Webmail.Short = shortName + "-webmail"
	}
	dom.Webmail.Port = srv.FindUnusedPort()

	selector := dom.V_DKIM
	if selector == "" {
		selector = resource.DefaultSelector
	}
	dom.DKIMs = []resource.DKIM{{Selector: selector}}
	candidate := *org
	candidate.Domains = slices.Concat(org.Domains, []resource.Domain{dom})
	if err := candidate.ValidateFQDNs(); err != nil {
		return err
	}

	dkim, err := resource.GenerateDKIM(selector)
	if err != nil {
		return fmt.Errorf("create DKIM for domain %q: %w", name, err)
	}
	dom.DKIMs[0] = *dkim

	admin := resource.Account{
		CreatedAt: now,
		UpdatedAt: now,
		Email:     dom.AdminEmail(),
		IsAdmin:   true,
		RealName:  dom.AdminName,
		Recovery:  org.RelayEmail(),
		Password:  dom.AdminPswd,
		Aliases:   "postmaster,abuse",
	}
	if err := protocol.ValidateEmailAddress("admin", &admin.Email); err != nil {
		return err
	}
	if _, err := admin.EnsurePassword(); err != nil {
		return err
	}
	adminMsg := "generating admin account"
	ui.Record("%s %s", ui.PrefixAction, adminMsg)
	accounts := []resource.Account{admin}

	if dom.DomName == org.Origin {
		relay := resource.Account{
			CreatedAt: now,
			UpdatedAt: now,
			Email:     org.RelayLocal + "@" + dom.DomName,
			RealName:  org.RelayName,
			Recovery:  org.AdminEmail(),
			Password:  org.RelayPswd,
		}
		if err := protocol.ValidateEmailAddress("relay", &relay.Email); err != nil {
			return err
		}
		if _, err := relay.EnsurePassword(); err != nil {
			return err
		}
		relayMsg := "generating relay account"
		ui.Record("%s %s", ui.PrefixAction, relayMsg)
		if relay.Email == admin.Email {
			return fmt.Errorf("admin and relay accounts share email address %q", admin.Email)
		}
		accounts = append(accounts, relay)
	}

	ui.Action(fmt.Sprintf("creating domain %q", dom.DomName))
	ui.Print(ui.String())

	org.Domains = candidate.Domains
	sort.Slice(org.Domains, func(i, j int) bool {
		return org.Domains[i].DomName < org.Domains[j].DomName
	})
	org.Accounts = append(org.Accounts, accounts...)
	org.SortAccounts()

	if err := org.SaveOrganizationForMailServer(); err != nil {
		return err
	}
	ui.Verified(fmt.Sprintf("domain %q has been created", dom.DomName))

	return nil
}
