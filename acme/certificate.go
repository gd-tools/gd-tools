package acme

import (
	"crypto"
	"fmt"
	"os"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/registration"
)

// User and its methods are required by LEGO.
type User struct {
	Email        string
	Registration *registration.Resource
	Key          crypto.PrivateKey
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) GetRegistration() *registration.Resource {
	return u.Registration
}

func (u *User) GetPrivateKey() crypto.PrivateKey {
	return u.Key
}

// GetCertificate obtains an ACME certificate using a DNS-01 challenge.
func GetCertificate(provider, token, email string, domains []string, key crypto.PrivateKey) (*certificate.Resource, error) {
	if len(domains) == 0 {
		return nil, fmt.Errorf("missing domains in certificate request")
	}

	dnsProvider, err := newDNSProvider(provider, token)
	if err != nil {
		return nil, err
	}

	user := &User{
		Email: email,
		Key:   key,
	}

	config := lego.NewConfig(user)
	config.Certificate.KeyType = certcrypto.RSA2048

	if os.Getenv("GDT_LEGO_STAGING") != "" {
		config.CADirURL = lego.LEDirectoryStaging
	} else {
		config.CADirURL = lego.LEDirectoryProduction
	}

	client, err := lego.NewClient(config)
	if err != nil {
		return nil, err
	}

	if err := client.Challenge.SetDNS01Provider(dnsProvider); err != nil {
		return nil, err
	}

	reg, err := client.Registration.Register(
		registration.RegisterOptions{TermsOfServiceAgreed: true},
	)
	if err != nil {
		return nil, err
	}
	user.Registration = reg

	request := certificate.ObtainRequest{
		Domains: domains,
		Bundle:  true,
	}

	return client.Certificate.Obtain(request)
}
