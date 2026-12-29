package gui

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
)

//go:embed icons/copy.svg
var copyIconSource []byte

var copyIcon = ui.MustParseSVG(copyIconSource)

func CopyButton(signal *ui.Signal[string]) ui.Element {
	style := ResultField()
	style = append(style, s.Grow(0))
	return ui.Button("").
		Style(style...).
		Children(func() {
			ui.Icon(copyIcon)
		}).
		OnClick(func() {
			if err := clipboard.WriteAll(signal.Peek()); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		}).Tooltip("Copiar")
}
