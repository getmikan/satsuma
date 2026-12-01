package ipc

import (
	"errors"
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
)

// Boundary validation of the params: everything the schema says about a
// field is checked here, before the service sees it.

func validateSettingsUpdate(p *apiv1.SettingsUpdateParams) error {
	return prefixField("settings.", config.ValidateSettings(p.Settings))
}

func validateID(p *apiv1.IDParams) error {
	return config.ValidateProfileID("id", p.ID)
}

func validateProfilePut(p *apiv1.ProfilePutParams) error {
	return config.ValidateProfilePut(p.ID, p.Name, len(p.Content))
}

func validateValidate(p *apiv1.ValidateParams) error {
	return config.ValidateProfileSize(len(p.Content))
}

func validateNetworkReport(p *apiv1.NetworkReport) error {
	if err := config.ValidateInterfaceName("interface", p.Interface); err != nil {
		return err
	}
	if strings.HasSuffix(p.Interface, "*") {
		return &config.FieldError{Field: "interface", Reason: "a name, not a pattern"}
	}
	if len(p.DNSServers) > apiv1.MaxReportDNSServer {
		return &config.FieldError{Field: "dns_servers", Reason: fmt.Sprintf("at most %d items", apiv1.MaxReportDNSServer)}
	}
	for i, server := range p.DNSServers {
		if err := config.ValidateIPAddress(fmt.Sprintf("dns_servers[%d]", i), server); err != nil {
			return err
		}
	}
	if err := config.ValidateOneOf("private_dns.mode", p.PrivateDNS.Mode,
		apiv1.PrivateDNSOff, apiv1.PrivateDNSOpportunistic, apiv1.PrivateDNSHostname, apiv1.PrivateDNSUnknown); err != nil {
		return err
	}
	if p.PrivateDNS.Hostname != "" {
		return config.ValidateDomain("private_dns.hostname", p.PrivateDNS.Hostname)
	}
	return nil
}

func validateLogsTail(p *apiv1.LogsTailParams) error {
	if err := config.ValidateOneOf("source", p.Source, apiv1.SourceDaemon, apiv1.SourceCitrus); err != nil {
		return err
	}
	if p.Limit < 1 || p.Limit > apiv1.MaxLogsTail {
		return &config.FieldError{Field: "limit", Reason: fmt.Sprintf("must be 1..%d", apiv1.MaxLogsTail)}
	}
	return nil
}

func validateCoreUpdate(p *apiv1.CoreUpdateParams) error {
	if err := config.ValidateOneOf("target", p.Target, apiv1.UpdateCore, apiv1.UpdateUI, apiv1.UpdateGeo); err != nil {
		return err
	}
	return config.ValidateOneOf("channel", p.Channel, apiv1.ChannelRelease, apiv1.ChannelMain, apiv1.ChannelDev)
}

func validateAgeKey(p *apiv1.AgeKeyParams) error {
	if p.Key != "" && !apiv1.AgeKeyRE.MatchString(p.Key) {
		return &config.FieldError{Field: "key", Reason: "not an age secret key"}
	}
	return nil
}

func validateAuthIssue(p *apiv1.AuthIssueParams) error {
	return config.ValidatePackageName("package", p.Package)
}

func prefixField(prefix string, err error) error {
	var field *config.FieldError
	if errors.As(err, &field) {
		return &config.FieldError{Field: prefix + field.Field, Reason: field.Reason}
	}
	return err
}
