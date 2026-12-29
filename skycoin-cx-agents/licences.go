// Package agentslicence holds the licence texts of the agent code in this
// folder, which the app shows.
package agentslicence

import _ "embed"

// AGPLText is the GNU Affero General Public License, version 3.
//
//go:embed LICENSE
var AGPLText string

// ThirdPartyText is the notices of the projects that the agents were ported
// from.
//
//go:embed THIRD-PARTY-LICENSES.md
var ThirdPartyText string
