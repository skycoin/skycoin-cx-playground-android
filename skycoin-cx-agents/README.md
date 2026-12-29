# Agent code from skycoin-cx-agents

The app bundles Femtoclaw TUI, Zclaw TUI and Femtoclaw replay from this folder.
It is a copy of parts of
[skycoin/skycoin-cx-agents](https://github.com/skycoin/skycoin-cx-agents) at
commit ab4d97cb901ac59bb6b23af599f052678944cec3.

## Licence

Everything in this folder is under the GNU Affero General Public License,
version 3 only (AGPL-3.0-only), see [LICENSE](LICENSE). The code ported from
femtoclaw, mimiclaw and zclaw also keeps its MIT notices, see
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md).
[COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md) is the offer of another licence.

The rest of the repository is under the licence in its [LICENSE](../LICENSE).

## Changes

The copied folders are not changed. These files were added on 2026-12-29:

- `t0-cxtui-cx.app/N00904-tui-program-file-run.cx` replaces the file of the same
  name in `t0-cxtui-cx`. `/run` also takes the path that the agent names, such
  as `/spiffs/primes.cx`.
- `licences.go` gives the licence texts to the app.

`t0-femtoclaw-cx.test` has only the recording that the app replays. The other
tests and the tools are in skycoin-cx-agents.

## Update

Copy the same folders and the three licence files from a newer commit, compare
the replaced file with its new original, write the commit above and run
`make bundle` and `make test`.
