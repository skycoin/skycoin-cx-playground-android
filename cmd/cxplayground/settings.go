package main

import (
	"fmt"
	"log"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/widget"
	"github.com/0magnet/gio/widget/material"

	"github.com/skycoin/skycoin-cx-playground-android/modelbackend"
)

// settingsScreen edits where the model requests of the agents go and whether
// programs from the network may run. The key is kept in the app's private files
// dir and never shown again.
type settingsScreen struct {
	settings  modelbackend.Settings
	providers []widget.Clickable
	url       widget.Editor
	model     widget.Editor
	key       widget.Editor
	save      widget.Clickable
	forgetKey widget.Clickable
	status    string
	scroll    layout.List

	// Programs from the network, stored as soon as it is changed.
	network       bool
	networkSwitch widget.Clickable
	networkStatus string

	// licences is set while the licence texts are open.
	licences     *licencesScreen
	licencesOpen widget.Clickable
}

func newSettingsScreen() *settingsScreen {
	s := &settingsScreen{scroll: layout.List{Axis: layout.Vertical}, providers: make([]widget.Clickable, len(modelbackend.Providers))}
	for _, e := range []*widget.Editor{&s.url, &s.model, &s.key} {
		e.SingleLine = true
	}
	s.key.Mask = '*'
	dir, err := app.DataDir()
	if err == nil {
		s.settings, err = modelbackend.SettingsRead(dir)
		var networkErr error
		if s.network, networkErr = networkProgramsRead(dir); networkErr != nil {
			s.networkStatus = fmt.Sprintf("read as off: %v", networkErr)
		}
	}
	if err != nil {
		s.status = fmt.Sprintf("settings: %v", err)
	}
	s.url.SetText(s.settings.URL)
	s.model.SetText(s.settings.Model)
	return s
}

// modelSettingsLoad returns the settings the terminal apps use. In test
// mode a backend URL property replaces them, see testmode.go.
func modelSettingsLoad(test testSettings) modelbackend.Settings {
	if test.modelBackend != "" {
		return modelbackend.Settings{Provider: modelbackend.ProviderBackend, URL: test.modelBackend}
	}
	dir, err := app.DataDir()
	if err != nil {
		return modelbackend.Settings{Provider: modelbackend.ProviderBackend}
	}
	s, err := modelbackend.SettingsRead(dir)
	if err != nil {
		log.Printf("cxplayground: %v", err)
	}
	return s
}

func (u *ui) layoutSettings(gtx layout.Context) {
	s := u.settings
	if s.licencesOpen.Clicked(gtx) {
		s.licences = newLicencesScreen()
		u.trace.printf("licences open")
		u.w.Invalidate()
	}
	if u.back.Clicked(gtx) {
		u.settings = nil
		u.w.Invalidate()
		return
	}
	for i := range s.providers {
		if s.providers[i].Clicked(gtx) {
			s.settings.Provider = modelbackend.Providers[i]
		}
	}
	if s.save.Clicked(gtx) {
		s.settings.URL, s.settings.Model = s.url.Text(), s.model.Text()
		if typed := s.key.Text(); typed != "" {
			s.settings.Key = typed
		}
		s.key.SetText("")
		s.status = "saved"
		dir, err := app.DataDir()
		if err == nil {
			err = modelbackend.SettingsWrite(dir, s.settings)
		}
		if err != nil {
			s.status = fmt.Sprintf("not saved: %v", err)
		}
	}
	if s.forgetKey.Clicked(gtx) {
		s.settings.Key = ""
		s.key.SetText("")
		s.status = "key forgotten, save to keep it so"
	}
	if s.networkSwitch.Clicked(gtx) {
		dir, err := app.DataDir()
		if err == nil {
			err = networkProgramsWrite(dir, !s.network)
		}
		if err != nil {
			s.networkStatus = fmt.Sprintf("not saved: %v", err)
		} else {
			s.network, s.networkStatus = !s.network, ""
			u.trace.printf("network programs on=%t", s.network)
		}
	}
	network, networkSwitch := "off", "[ turn on ]"
	if s.network {
		network, networkSwitch = "on", "[ turn off ]"
	}
	provider := s.settings.Provider
	urlHint := modelbackend.ProviderDefaultURL[provider]
	modelHint := modelbackend.ProviderDefaultModel[provider]
	urlLabel, providerText := "URL of your own server", "Your messages and the files the agent reads go to the server you run."
	if provider != modelbackend.ProviderBackend {
		urlLabel = "URL"
		providerText = "Your messages and the files the agent reads go to " + modelbackend.ProviderText[provider] + ", or to the URL below. The service of " + modelbackend.ProviderText[provider] + " is not free software and needs an account."
	}
	if modelHint == "" {
		modelHint = "the agent's own model"
	}
	keyHint := "API key, kept on this phone only"
	if s.settings.Key != "" {
		keyHint = s.settings.KeyText() + ", enter a new one to replace it"
	}
	editor := func(e *widget.Editor, label, hint string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, dim, label, false) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						ed := material.Editor(u.th, e, hint)
						ed.Font, ed.TextSize, ed.Color, ed.HintColor = mono, textSize, fg, dim
						return ed.Layout(gtx)
					}),
				)
			})
		})
	}
	button := func(c *widget.Clickable, label string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return u.text(gtx, link, label, false)
			})
		})
	}
	page.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						button(&u.back, "< apps  "),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.line(gtx, span{fg, "Settings"}) }),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, dim, s.settings.Summary(), true) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var buttons []layout.FlexChild
					for i, name := range modelbackend.Providers {
						c := dim
						if name == provider {
							c = link
						}
						buttons = append(buttons, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.providers[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return u.text(gtx, c, "["+modelbackend.ProviderText[name]+"] ", false)
								})
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, buttons...)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, dim, providerText, true) }),
			editor(&s.url, urlLabel, urlHint),
			editor(&s.model, "model", modelHint),
		}
		if provider != modelbackend.ProviderBackend {
			children = append(children, editor(&s.key, "key", keyHint))
		}
		children = append(children,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx, button(&s.save, "[ save ]  "), button(&s.forgetKey, "[ forget key ]"))
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, dim, s.status, true) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return u.line(gtx, span{fg, "Programs from the network: "}, span{link, network})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.text(gtx, dim, "Some apps of the list fetch a CX program from a server and run it. The app checks its signature and gives it no files and no processes, but it can open network connections.", true)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx, button(&s.networkSwitch, networkSwitch))
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, refused, s.networkStatus, true) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return u.line(gtx, span{fg, "Licence and source"}) })
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.text(gtx, dim, licenceSummary(), true) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx, button(&s.licencesOpen, "[ show the licences ]"))
				})
			}),
		)
		// One item that scrolls, as the page is longer than a small screen.
		return s.scroll.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})
}
