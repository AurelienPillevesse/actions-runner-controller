package multiclient

import (
	"testing"

	"github.com/actions/actions-runner-controller/apis/actions.github.com/v1alpha1/appconfig"
)

func TestIdentifierDistinguishesProxyConfigurations(t *testing.T) {
	base := ClientForOptions{
		GithubConfigURL: "https://github.com/org/repo",
		AppConfig:       appconfig.AppConfig{Token: "token"},
		Namespace:       "ns",
	}
	first := base
	first.ProxyIdentifier = `http:"http://proxy-a:8080",https:"",noProxy:""`
	second := base
	second.ProxyIdentifier = `http:"http://proxy-b:8080",https:"",noProxy:""`

	firstID, err := first.identifier()
	if err != nil {
		t.Fatal(err)
	}
	secondID, err := second.identifier()
	if err != nil {
		t.Fatal(err)
	}
	if firstID == secondID {
		t.Fatal("clients with different proxies share a cache identifier")
	}
}
