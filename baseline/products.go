package baseline

import (
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
	"github.com/spf13/cobra"
)

const ProductsTemplate = "system/products.json"

// Release describes one specific release entry for a product.
type Release struct {
	Number   string            `json:"number"`
	Download protocol.Download `json:"download"`
}

// Product describes a managed application such as Nextcloud or WordPress.
type Product struct {
	Name      string    `json:"name"`
	SourceURL string    `json:"source_url"`
	Default   string    `json:"default"`
	Versions  []Release `json:"versions"`
}

// LoadAllProducts loads the products embedded in the gdt binary.
func LoadAllProducts() []Product {
	var products []Product

	render.JSON(ProductsTemplate, nil, &products)

	for i := range products {
		prod := &products[i]
		for j := range prod.Versions {
			rel := &prod.Versions[j]
			if err := rel.Download.EnsureFilename(); err != nil {
				panic(err)
			}
		}
	}

	return products
}

// FindRelease returns one product and one selected release.
// If not found, it is reported instead of falling into panic.
func FindRelease(name, num string) (*Product, *Release, error) {
	products := LoadAllProducts()

	for i := range products {
		if products[i].Name == name {
			prod := &products[i]

			if num == "" {
				num = prod.Default
			}

			for j := range prod.Versions {
				rel := &prod.Versions[j]
				if rel.Number == num {
					return prod, rel, nil
				}
			}
		}
	}

	return nil, nil, fmt.Errorf("could not find release %q of product %q", num, name)
}

// ReleaseCandidate describes one completion candidate for shell completion.
type ReleaseCandidate struct {
	Value       string
	Description string
	Default     bool
}

// ReleaseCandidates returns all selectable releases for shell completion or UI.
func (prod *Product) ReleaseCandidates() []ReleaseCandidate {
	out := make([]ReleaseCandidate, 0, len(prod.Versions))

	for _, rel := range prod.Versions {
		c := ReleaseCandidate{
			Value:       rel.Number,
			Description: rel.Number,
			Default:     rel.Number == prod.Default,
		}

		if c.Default {
			c.Description += " (default)"
		}

		out = append(out, c)
	}

	return out
}

// Info returns formatted information for the given product.
func (prod *Product) Info() []string {
	var bld protocol.Builder

	bld.Addf("Product:    %s", prod.Name)

	if prod.SourceURL != "" {
		bld.Addf("Source URL: %s", prod.SourceURL)
	}

	bld.Add("Known releases:")

	for _, rel := range prod.Versions {

		line := rel.Number

		if rel.Number == prod.Default {
			line += " (default)"
		}

		bld.Addf("  - %s", line)

		bld.Addf("    File:       %s", rel.Download.Filename)

		if dir := rel.Download.Directory; dir != "" {
			bld.Addf("    Directory:  %s", dir)
		}

		bld.Addf("    Binary:     %v", rel.Download.Binary)

		if rel.Download.MD5 != "" {
			bld.Addf("    MD5:        %s", rel.Download.MD5)
		}

		if rel.Download.SHA256 != "" {
			bld.Addf("    SHA256:     %s", rel.Download.SHA256)
		}

		if rel.Download.SHA512 != "" {
			bld.Addf("    SHA512:     %s", rel.Download.SHA512)
		}

		bld.Addf("    URL:        %s", rel.Download.DownloadURL)
	}

	return bld.Lines()
}

// DefaultVersion returns the default version for a docker image.
func DefaultVersion(name string) string {
	_, rel, err := FindRelease(name, "")
	if err != nil {
		panic(err)
	}

	return rel.Number
}

// AddVersionOptions lists supported versions in help and shell completion.
func AddVersionOptions(cmd *cobra.Command, name string, dflt string) {
	prod, _, err := FindRelease(name, "")
	if err != nil {
		panic(err)
	}

	var validReleases []string
	var versions []string

	for _, version := range prod.ReleaseCandidates() {
		versions = append(versions, version.Value)
		if version.Value == dflt {
			validReleases = append(validReleases, version.Value+"\tdefault")
		} else {
			validReleases = append(validReleases, version.Value)
		}
	}

	if flag := cmd.Flags().Lookup("version"); flag != nil {
		flag.Usage += ". Available versions: " + strings.Join(versions, ", ")
	}

	_ = cmd.RegisterFlagCompletionFunc(
		"version",
		func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return validReleases, cobra.ShellCompDirectiveNoFileComp
		},
	)
}
