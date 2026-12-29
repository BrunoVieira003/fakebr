package gui

import (
	_ "embed"
	"fakebr/internal"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
}

func cnpjField(signal *ui.Signal[string], legacySignal *ui.Signal[bool]) ui.Element {
	return ui.Column().
		Style(s.Gap(8)).
		Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text(signal).Selectable().Style(ResultField()...)
				CopyButton(signal)
				ui.Button("Gerar").OnClick(func() {
					signal.Set(internal.GerarCNPJ(internal.CNPJConfig{Alpha: legacySignal.Peek()}))
				})
			})

			ui.Switch(legacySignal, "Alfanumérico")
		})
}

func cpfField(signal *ui.Signal[string]) ui.Element {
	return ui.Row().Style(s.Grow(1), s.Gap(4)).Children(func() {
		ui.Text(signal).Selectable().Style(ResultField()...)
		CopyButton(signal)
		ui.Button("Gerar").OnClick(func() {
			signal.Set(internal.GerarCPF())
		})
	})
}

func ieField(signal *ui.Signal[string], ufSignal *ui.Signal[string]) ui.Element {
	return ui.Column().
		Style(s.Gap(8)).
		Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text(signal).Selectable().Style(ResultField()...)
				CopyButton(signal)
				ui.Button("Gerar").OnClick(func() {
					signal.Set(internal.GerarIE(ufSignal.Peek()))
				})
			})

			ui.Select(ufSignal, internal.UFs)
		})
}

func (a *app) view() {
	container := ui.Column().Style(s.Gap(4), s.Padding(10))
	cnpj := ui.NewSignal(internal.GerarCNPJ(internal.CNPJConfig{}))
	cnpjAlpha := ui.NewSignal(false)

	cpf := ui.NewSignal(internal.GerarCPF())

	ie := ui.NewSignal(internal.GerarIE(""))
	uf := ui.NewSignal("SP")

	container.
		Style(s.Gap(16)).
		Children(func() {
			ui.Column().Children(func() {
				ui.Text("CNPJ").Style(s.Grow(1))
				cnpjField(cnpj, cnpjAlpha)
			})

			ui.Column().Children(func() {
				ui.Text("CPF").Style(s.Grow(1))
				cpfField(cpf)
			})

			ui.Column().Children(func() {
				ui.Text("IE").Style(s.Grow(1))
				ieField(ie, uf)
			})
		})
}

func setupWindow() *app {
	return &app{}
}

func StartWindow() {
	a := setupWindow()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Fakebr",
			Width:     480,
			Height:    360,
			MinWidth:  320,
			MinHeight: 280,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
