package mode_audit

import (
	"fmt"
	"strconv"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
	"github.com/TheManticoreProject/Manticore/network/ldap/ldap_attributes"
	"github.com/TheManticoreProject/Manticore/windows/credentials"
	"github.com/TheManticoreProject/delegations/utils"
	goldap "github.com/go-ldap/ldap/v3"
)

func isLegitimateUnconstrainedDelegation(userAccountControl int) bool {
	return userAccountControl&int(ldap_attributes.UAF_SERVER_TRUST_ACCOUNT) != 0
}

func suspiciousUnconstrainedDelegationResults(searchResults []*goldap.Entry) []*goldap.Entry {
	filteredResults := searchResults[:0]
	for _, entry := range searchResults {
		userAccountControl, err := strconv.Atoi(entry.GetAttributeValue("userAccountControl"))
		if err != nil {
			logger.Warn(fmt.Sprintf("Error getting userAccountControl: %s", err))
			continue
		}
		if !isLegitimateUnconstrainedDelegation(userAccountControl) {
			filteredResults = append(filteredResults, entry)
		}
	}
	return filteredResults
}

// AuditUnconstrainedDelegations retrieves unconstrained delegations for a given domain controller.
//
// Parameters:
//
//	domainController (string): The hostname or IP address of the domain controller.
//	ldapPort (int): The port number to connect to on the LDAP server. Must be in the range 1-65535.
//	creds (*credentials.Credentials): The credentials for authentication.
//	useLdaps (bool): A flag indicating whether to use LDAPS (LDAP over SSL).
//	useKerberos (bool): A flag indicating whether to use Kerberos for authentication.
//	debug (bool): A flag indicating whether to print debug information.
//
// Returns:
//
//	An error if the operation fails, nil otherwise.
func AuditUnconstrainedDelegations(ldapHost string, ldapPort int, creds *credentials.Credentials, useLdaps bool, useKerberos bool, distinguishedName string, debug bool, ignoreLegitimate bool) error {
	ldapSession, err := ldap.NewSession(ldapHost, ldapPort, creds, useLdaps, useKerberos)
	if err != nil {
		return fmt.Errorf("error creating LDAP session: %s", err)
	}
	success, err := ldapSession.Connect()
	if !success {
		return fmt.Errorf("error performing LDAP search: %s", err)
	}
	defer ldapSession.Close()

	query := "(&"
	// We are looking for either a user, computer or person
	query += "(|(objectClass=computer)(objectClass=person)(objectClass=user))"
	if len(distinguishedName) > 0 {
		// Searching for the object with the given distinguished name
		query += fmt.Sprintf("(distinguishedName=%s)", utils.EscapeLDAPFilterValue(distinguishedName))
	}
	// With the userAccountControl attribute set to the flag UAF_TRUSTED_FOR_DELEGATION (unconstrained delegation)
	query += fmt.Sprintf("(userAccountControl:1.2.840.113556.1.4.803:=%d)", ldap_attributes.UAF_TRUSTED_FOR_DELEGATION)
	// Closing the first AND
	query += ")"
	searchResults, err := ldapSession.QueryWholeSubtree("", query, []string{"userAccountControl"})
	if err != nil {
		return fmt.Errorf("error performing LDAP search: %s", err)
	}
	if ignoreLegitimate {
		searchResults = suspiciousUnconstrainedDelegationResults(searchResults)
	}

	if len(searchResults) != 0 {
		logger.Print(fmt.Sprintf("[>] Unconstrained Delegations (\x1b[93m%d\x1b[0m):", len(searchResults)))
		for k, entry := range searchResults {
			userAccountControl, err := strconv.Atoi(entry.GetAttributeValue("userAccountControl"))
			if err != nil {
				logger.Warn(fmt.Sprintf("Error getting userAccountControl: %s", err))
				continue
			}

			auditString := ""
			if isLegitimateUnconstrainedDelegation(userAccountControl) {
				auditString = "(\x1b[92mLegitimate\x1b[0m: DC)"
			} else if userAccountControl&int(ldap_attributes.UAF_PARTIAL_SECRETS_ACCOUNT) == int(ldap_attributes.UAF_PARTIAL_SECRETS_ACCOUNT) {
				auditString = "(\x1b[91mSuspicious\x1b[0m: RODCs do not have unconstrained delegation by default)"
			} else {
				auditString = "(\x1b[91mSuspicious\x1b[0m)"
			}

			if k < len(searchResults)-1 {
				logger.Print(fmt.Sprintf("  ├── \x1b[94m%s\x1b[0m %s", entry.DN, auditString))
			} else {
				logger.Print(fmt.Sprintf("  └── \x1b[94m%s\x1b[0m %s", entry.DN, auditString))
			}
		}
		logger.Print("")
	} else {
		logger.Print("[>] Unconstrained Delegations (0)")
	}

	// Query for DCs without unconstrained delegation
	query = "(&"
	// Looking for domain controllers
	query += fmt.Sprintf("(userAccountControl:1.2.840.113556.1.4.803:=%d)", ldap_attributes.UAF_SERVER_TRUST_ACCOUNT)
	// Without unconstrained delegation flag
	query += fmt.Sprintf("(!(userAccountControl:1.2.840.113556.1.4.803:=%d))", ldap_attributes.UAF_TRUSTED_FOR_DELEGATION)
	// That are not RODCs
	query += fmt.Sprintf("(!(userAccountControl:1.2.840.113556.1.4.803:=%d))", ldap_attributes.UAF_PARTIAL_SECRETS_ACCOUNT)
	// Searching for the object with the given distinguished name
	if len(distinguishedName) > 0 {
		query += fmt.Sprintf("(distinguishedName=%s)", utils.EscapeLDAPFilterValue(distinguishedName))
	}
	query += ")"
	searchResults, err = ldapSession.QueryWholeSubtree("", query, []string{"userAccountControl"})
	if err != nil {
		return fmt.Errorf("error performing LDAP search: %s", err)
	}

	if len(searchResults) != 0 {
		logger.Print(fmt.Sprintf("[>] Domain Controllers without Unconstrained Delegation (\x1b[93m%d\x1b[0m):", len(searchResults)))
		for k, entry := range searchResults {
			auditString := "(\x1b[91mSuspicious\x1b[0m: DCs should have unconstrained delegation)"

			if k < len(searchResults)-1 {
				logger.Print(fmt.Sprintf("  ├── \x1b[94m%s\x1b[0m %s", entry.DN, auditString))
			} else {
				logger.Print(fmt.Sprintf("  └── \x1b[94m%s\x1b[0m %s", entry.DN, auditString))
			}
		}
		logger.Print("")
	}

	return nil
}
