package account

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/render"
	"github.com/gd-tools/gd-tools/resource"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/afero"
)

type letterData struct {
	Language    ui.Language
	DisplayName string
	Domain      string
	FQDN        string
	Logo        template.URL
	Date        string

	Email    string
	Password string
	RealName string
	Recovery string
	Aliases  []string

	PortalURL string
}

func CreateAccountLetter(lyt *layout.Layout, acct *resource.Account) error {
	content, err := renderAccountLetter(lyt, acct)
	if err != nil {
		return err
	}

	dir := "Accounts"
	if err := lyt.FS.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create directory %q: %w", dir, err)
	}

	filename := filepath.Join(dir, acct.Email+".pdf")
	pdf, err := render.HTMLToPDF(content)
	if err != nil {
		return fmt.Errorf("generate password letter: %w", err)
	}

	if err := saveAccountLetter(lyt, filename, pdf); err != nil {
		return err
	}

	return nil
}

func renderAccountLetter(lyt *layout.Layout, acct *resource.Account) ([]byte, error) {
	org := acct.Organization
	dom := acct.Domain

	if acct.Password == "" {
		return nil, fmt.Errorf("account %q has no initial password", acct.Email)
	}

	data := letterData{
		Language:    ui.OrganizationLanguage(org.Language),
		DisplayName: dom.DisplayName,
		Domain:      dom.DomainName,
		FQDN:        dom.SelfcareFQDN(),
		Date:        time.Now().Format("02.01.2006"),

		Email:    acct.Email,
		Password: acct.Password,
		RealName: acct.RealName,
		Recovery: acct.Recovery,
		Aliases:  acct.AliasList(),

		PortalURL: "https://" + dom.SelfcareFQDN(),
	}

	if data.DisplayName == "" {
		data.DisplayName = org.DisplayName
	}
	if data.DisplayName == "" {
		data.DisplayName = dom.DomainName
	}

	logoFile := dom.LogoFile
	if logoFile == "" {
		logoFile = org.LogoFile
	}
	if logoFile != "" {
		logo, err := loadLetterLogo(lyt, logoFile)
		if err != nil {
			return nil, err
		}
		data.Logo = logo
	}

	return render.ParseHTML("account/password.html", data), nil

}

func loadLetterLogo(lyt *layout.Layout, filename string) (template.URL, error) {
	content, err := afero.ReadFile(lyt.FS, filename)
	if err != nil {
		return "", fmt.Errorf("read logo file %q: %w", filename, err)
	}

	mimeType := http.DetectContentType(content)

	switch mimeType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
	default:
		return "", fmt.Errorf("unsupported logo format %q in %q", mimeType, filename)
	}

	return template.URL(
		"data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(content),
	), nil
}

func saveAccountLetter(lyt *layout.Layout, filename string, content []byte) error {
	file, err := afero.TempFile(lyt.FS, filepath.Dir(filename), ".letter-*")
	if err != nil {
		return err
	}

	defer lyt.FS.Remove(file.Name())

	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return lyt.FS.Rename(file.Name(), filename)
}
