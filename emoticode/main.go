package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(theme.LightTheme())
	w := a.NewWindow("EmotiCode - Analisador Lexico")
	w.Resize(fyne.NewSize(1000, 700))

	input := widget.NewMultiLineEntry()
	input.SetPlaceHolder("Digite ou carregue o codigo-fonte EmotiCode...")

	tokensOutput := widget.NewMultiLineEntry()
	tokensOutput.Disable()
	errorsOutput := widget.NewMultiLineEntry()
	errorsOutput.Disable()

	status := widget.NewLabel("Pronto")

	analyze := func() {
		source := input.Text
		lexer := NewLexer(source)
		tokens, errors := lexer.Lex()

		var tokenLines []string
		for _, t := range tokens {
			tokenLines = append(tokenLines, fmt.Sprintf("Linha: %02d - Coluna %02d - Token:<%s, %s>", t.Line, t.Column, t.Type, t.Lexeme))
		}
		if len(tokenLines) == 0 {
			tokenLines = []string{"Nenhum token reconhecido."}
		}
		tokensOutput.SetText(strings.Join(tokenLines, "\n"))

		var errorLines []string
		for _, e := range errors {
			errorLines = append(errorLines, fmt.Sprintf("Linha: %02d - Coluna %02d - Erro: %s", e.Line, e.Column, e.Message))
		}
		if len(errorLines) == 0 {
			errorLines = []string{"Nenhum erro lexico encontrado."}
		}
		errorsOutput.SetText(strings.Join(errorLines, "\n"))

		status.SetText(fmt.Sprintf("Tokens: %d | Erros: %d", len(tokens), len(errors)))
	}

	openButton := widget.NewButtonWithIcon("Abrir Arquivo", theme.FolderOpenIcon(), func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if rc == nil {
				return
			}
			defer rc.Close()
			data, readErr := os.ReadFile(rc.URI().Path())
			if readErr != nil {
				dialog.ShowError(readErr, w)
				return
			}
			input.SetText(string(data))
			status.SetText("Arquivo carregado: " + filepath.Base(rc.URI().Path()))
		}, w)
		fd.SetFilter(storage.NewExtensionFileFilter([]string{"emo", "emj", "txt"}))
		fd.Show()
	})

	analyzeButton := widget.NewButtonWithIcon("Analisar", theme.SearchIcon(), analyze)

	clearButton := widget.NewButtonWithIcon("Limpar", theme.ContentClearIcon(), func() {
		input.SetText("")
		tokensOutput.SetText("")
		errorsOutput.SetText("")
		status.SetText("Pronto")
	})

	saveButton := widget.NewButtonWithIcon("Salvar Saida", theme.DocumentSaveIcon(), func() {
		fd := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if wc == nil {
				return
			}
			defer wc.Close()
			content := "TOKENS\n" + tokensOutput.Text + "\n\nERROS\n" + errorsOutput.Text
			_, writeErr := wc.Write([]byte(content))
			if writeErr != nil {
				dialog.ShowError(writeErr, w)
				return
			}
			status.SetText("Saida salva.")
		}, w)
		fd.SetFileName("saida_lexica.txt")
		fd.Show()
	})

	toolbar := container.NewHBox(openButton, analyzeButton, clearButton, saveButton, layout.NewSpacer(), status)

	outputTabs := container.NewAppTabs(
		container.NewTabItem("Tokens", container.NewMax(tokensOutput)),
		container.NewTabItem("Erros", container.NewMax(errorsOutput)),
	)

	content := container.NewBorder(toolbar, nil, nil, nil,
		container.NewHSplit(
			container.NewVBox(widget.NewLabel("Codigo-fonte"), input),
			container.NewVBox(widget.NewLabel("Saida"), outputTabs),
		),
	)

	w.SetContent(content)
	w.ShowAndRun()
}
