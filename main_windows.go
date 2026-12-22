// SPDX-License-Identifier: AGPL-3.0-only

//go:build windows

package main

import (
	"os"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

var (
	colorSame      = walk.RGB(16, 124, 16)
	colorDifferent = walk.RGB(196, 43, 28)
	colorNeutral   = walk.RGB(96, 94, 92)
	colorPage      = walk.RGB(243, 243, 243)
)

type bannerStyle struct {
	text       walk.Color
	background walk.Color
}

var (
	styleSame      = bannerStyle{colorSame, walk.RGB(223, 246, 221)}
	styleDifferent = bannerStyle{colorDifferent, walk.RGB(253, 231, 233)}
	styleNeutral   = bannerStyle{colorNeutral, walk.RGB(243, 243, 243)}
)

type application struct {
	window       *walk.Dialog
	pathEdit     *walk.LineEdit
	hexEdit      *walk.LineEdit
	outputEdit   *walk.LineEdit
	formatBox    *walk.ComboBox
	expectedEdit *walk.LineEdit
	resultLabel  *walk.Label
	metadataEdit *walk.TextEdit
	digest       digests
	formats      []outputFormat
}

func (app *application) showError(message string) {
	app.digest = nil
	app.hexEdit.SetText("")
	app.outputEdit.SetText("")
	app.metadataEdit.SetText("")
	app.paintBanner(styleDifferent, message)
}

func (app *application) showDigest() {
	app.hexEdit.SetText(formatHex(app.digest[algorithmSHA256]))
	app.showOutput()
	app.refreshResult()
}

func (app *application) showOutput() {
	index := app.formatBox.CurrentIndex()
	if app.digest == nil || index < 0 {
		return
	}
	app.outputEdit.SetText(app.formats[index].render(app.digest))
}

func formatNames(formats []outputFormat) []string {
	names := make([]string, 0, len(formats))
	for _, format := range formats {
		names = append(names, format.name)
	}
	return names
}

func (app *application) loadFile(path string) {
	app.pathEdit.SetText(path)
	digest, err := hashPath(path)
	if err != nil {
		app.showError("Could not read the file: " + err.Error())
		return
	}
	app.digest = digest
	app.showDigest()
	app.metadataEdit.SetText(formatEntries(collectMetadata(path)))
}

func (app *application) refreshResult() {
	if app.digest == nil {
		return
	}
	text, matches := describeComparison(app.digest, app.expectedEdit.Text())
	app.paintBanner(bannerFor(text, matches), text)
}

func (app *application) paintBanner(style bannerStyle, text string) {
	brush, err := walk.NewSolidColorBrush(style.background)
	if err == nil {
		app.resultLabel.SetBackground(brush)
	}
	app.resultLabel.SetTextColor(style.text)
	app.resultLabel.SetText(text)
}

func bannerFor(text string, matches bool) bannerStyle {
	if matches {
		return styleSame
	}
	if strings.HasPrefix(text, "DIFF") || strings.HasPrefix(text, "Not") {
		return styleDifferent
	}
	return styleNeutral
}

func (app *application) handleDrop(paths []string) {
	app.loadFile(paths[0])
}

func (app *application) browse() {
	dialog := new(walk.FileDialog)
	dialog.Title = "Choose a file"
	accepted, err := dialog.ShowOpen(app.window)
	if err == nil && accepted {
		app.loadFile(dialog.FilePath)
	}
}

func (app *application) copyHex() {
	walk.Clipboard().SetText(app.hexEdit.Text())
}

func (app *application) copyMetadata() {
	walk.Clipboard().SetText(app.metadataEdit.Text())
}

func (app *application) copyOutput() {
	walk.Clipboard().SetText(app.outputEdit.Text())
}

func (app *application) describe() Dialog {
	brush := SolidColorBrush{Color: colorPage}
	return Dialog{
		AssignTo:   &app.window,
		Title:      "fileinspect - hash and metadata",
		Font:       Font{Family: "Segoe UI", PointSize: 10},
		Background: brush,
		MinSize:    Size{Width: 960, Height: 780},
		Layout:     VBox{Margins: Margins{Left: 16, Top: 16, Right: 16, Bottom: 16}, Spacing: 10},
		Children:   app.describeChildren(),
	}
}

func (app *application) describeChildren() []Widget {
	return []Widget{
		app.describeFileGroup(),
		app.describeHashGroup(),
		app.describeCompareGroup(),
		app.describeDetailsGroup(),
	}
}

func card(title string, layout Layout, children []Widget) Widget {
	return Composite{
		Background: SolidColorBrush{Color: walk.RGB(255, 255, 255)},
		Layout:     VBox{Margins: Margins{Left: 16, Top: 12, Right: 16, Bottom: 16}, Spacing: 10},
		Children: []Widget{
			Label{Text: title, Font: Font{Family: "Segoe UI Semibold", PointSize: 11}},
			Composite{Layout: layout, Children: children},
		},
	}
}

func (app *application) describeFileGroup() Widget {
	return card("File", VBox{MarginsZero: true, Spacing: 8}, []Widget{
		Label{Text: "Drag a file onto this window, or choose one.", TextColor: colorNeutral},
		Composite{Layout: HBox{MarginsZero: true, Spacing: 8}, Children: []Widget{
			LineEdit{AssignTo: &app.pathEdit, ReadOnly: true},
			PushButton{Text: "Choose file...", MinSize: Size{Width: 120}, OnClicked: app.browse},
		}},
	})
}

func (app *application) describeHashGroup() Widget {
	return card("Hash", Grid{Columns: 3, MarginsZero: true, Spacing: 8}, []Widget{
		Label{Text: "SHA-256 (hex)"},
		LineEdit{AssignTo: &app.hexEdit, ReadOnly: true, Font: hashFont()},
		PushButton{Text: "Copy", MinSize: Size{Width: 80}, OnClicked: app.copyHex},
		ComboBox{
			MinSize:               Size{Width: 250},
			AssignTo:              &app.formatBox,
			Model:                 formatNames(app.formats),
			CurrentIndex:          0,
			OnCurrentIndexChanged: app.showOutput,
		},
		LineEdit{AssignTo: &app.outputEdit, ReadOnly: true, Font: hashFont()},
		PushButton{Text: "Copy", MinSize: Size{Width: 80}, OnClicked: app.copyOutput},
	})
}

func hashFont() Font {
	return Font{Family: "Consolas", PointSize: 10}
}

func (app *application) describeCompareGroup() Widget {
	return card("Compare with an expected hash", VBox{MarginsZero: true, Spacing: 8}, []Widget{
		Label{Text: "Paste the hash here (MD5, SHA-1, SHA-256, SHA-384 or SHA-512 as hex, Base64 or Base32).", TextColor: colorNeutral},
		LineEdit{AssignTo: &app.expectedEdit, OnTextChanged: app.refreshResult, Font: hashFont()},
		Label{
			AssignTo:      &app.resultLabel,
			Text:          "Drop a file to start.",
			TextColor:     colorNeutral,
			TextAlignment: AlignCenter,
			MinSize:       Size{Height: 44},
			Background:    SolidColorBrush{Color: walk.RGB(243, 243, 243)},
			Font:          Font{Family: "Segoe UI Semibold", PointSize: 11},
		},
	})
}

func (app *application) describeDetailsGroup() Widget {
	return card("File details", VBox{MarginsZero: true, Spacing: 8}, []Widget{
		TextEdit{AssignTo: &app.metadataEdit, ReadOnly: true, VScroll: true, MinSize: Size{Height: 260}, Font: hashFont()},
		Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
			HSpacer{},
			PushButton{Text: "Copy details", MinSize: Size{Width: 120}, OnClicked: app.copyMetadata},
		}},
	})
}

func (app *application) loadArguments(arguments []string) {
	if len(arguments) > 0 {
		app.loadFile(arguments[0])
	}
}

func main() {
	app := &application{formats: outputFormats()}
	if err := app.describe().Create(nil); err != nil {
		panic(err)
	}
	app.window.DropFiles().Attach(app.handleDrop)
	app.loadArguments(os.Args[1:])
	app.window.Run()
}
