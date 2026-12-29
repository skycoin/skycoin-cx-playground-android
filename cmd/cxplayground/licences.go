package main

import (
	"strings"

	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/widget"

	"github.com/skycoin/skycoin-cx-playground-android/benchsuite"
	agentslicence "github.com/skycoin/skycoin-cx-playground-android/skycoin-cx-agents"
)

// licenceSummary names the licence of the app and where its source is.
func licenceSummary() string {
	return "This app is free software under the GNU AGPL, version 3 only, as it contains the agents of skycoin-cx-agents. It comes with no warranty. The app's own code is under BSD-1-Clause.\n" +
		"Version " + benchsuite.AppVersion + ", source: https://github.com/skycoin/skycoin-cx-playground-android"
}

// licencesScreen shows the licence texts of the agents, one list item a line.
type licencesScreen struct {
	back  widget.Clickable
	lines []string
	list  layout.List
}

func newLicencesScreen() *licencesScreen {
	text := agentslicence.ThirdPartyText + "\n" + agentslicence.AGPLText
	return &licencesScreen{lines: strings.Split(text, "\n"), list: layout.List{Axis: layout.Vertical}}
}

func (u *ui) layoutLicences(gtx layout.Context) {
	s := u.settings.licences
	if s.back.Clicked(gtx) {
		u.settings.licences = nil
		u.w.Invalidate()
		return
	}
	page.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.back.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return u.text(gtx, link, "< settings  ", false)
							})
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.line(gtx, span{fg, "Licences"}) }),
					)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return s.list.Layout(gtx, len(s.lines), func(gtx layout.Context, i int) layout.Dimensions {
					return u.text(gtx, fg, s.lines[i], true)
				})
			}),
		)
	})
}
