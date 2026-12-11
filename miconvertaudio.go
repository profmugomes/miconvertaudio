// Copyright (c) 2026 Murilo Gomes <profmugomes.com.br>. All Rights Reserved.

// Licensed under the PolyForm Strict License 1.0.0.
// See LICENSE.md for details.

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/profmugomes/mgcolumnview/v3"
	"github.com/profmugomes/mgdialogbox/v3"
	"github.com/profmugomes/mgrun/v3"
	"github.com/profmugomes/mgsmartflow/v3"
)

const VERSION_APP = "1.0.0"
var a fyne.App

func GerarComando(entrada, saida string) string {	
	sExt := strings.ToLower(filepath.Ext(saida))
	
	var sComando strings.Builder
	fmt.Fprintf(&sComando, "ffmpeg -y -i \"%s\"", entrada)
	
	if sExt == "mp3" || sExt == "wav" {
		sComando.WriteString(" -vn")
	}
	
	switch sExt {
		case "mp3":
			sComando.WriteString(" -c:a libmp3lame -b:a 128k")
		case "wav": 
			sComando.WriteString(" -c:a pcm_s16le -ar 44100 -ac 2")
	}	
	fmt.Fprintf(&sComando, " \"%s\"", saida)
	
	return sComando.String()
}

func main() {
	a = app.NewWithID("br.com.profmugomes.miconvertaudio")
	a.SetIcon(resourceMiconvertaudioPng)
	a.Settings().SetTheme(&darkTheme{})
	
	w := a.NewWindow("MiConvertAudio")
	w.CenterOnScreen()
	w.SetFixedSize(true)
	w.Resize(fyne.NewSize(672,600))
	
	flow := mgsmartflow.New()
	
	w.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("Sobre", 
			fyne.NewMenuItem("Verificar Atualização", func() {
				sURL, _ := url.Parse("https://github.com/profmugomes/miconvertaudio/releases")
				a.OpenURL(sURL)
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Apoie MiConvertAudio", func() {
				sURL, _ := url.Parse("https://github.com/sponsors/profmugomes")
				a.OpenURL(sURL)
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Sobre MiConvertAudio", showAbout),
		),
	))
	
	var cv1 *mgcolumnview.ColumnView
	
	btnAdd := widget.NewButton("Adicionar", func() {
		mgdialogbox.NewOpenFile(a, "MiConvertAudio", []string{"*.mp4", "*.mkv", "*.ogg", ".mp3", ".wav"}, true, func(data []string) {
			for _, filename := range data {
				cv1.AddRow([]string{filename, ""})
			}
		})
	})
	
	btnRemover := widget.NewButton("Remover", func() {
		cv1.RemoveSelected()
	})
	
	btnRemoverTodos := widget.NewButton("Remover Todos", func() {
		cv1.RemoveAll()
	})
	
	flow.AddColumn(btnAdd, btnRemover, btnRemoverTodos)
	
	cv1 = mgcolumnview.NewColumnView([]string{"Arquivo", "Status"}, []float32{70, 500,100}, true)
	flow.AddRow(cv1)
	flow.Resize(cv1, w.Canvas().Size().Width - 7, 159)
	
	lblConverterPara := widget.NewLabel("Converter para:")
	lblConverterPara.TextStyle = fyne.TextStyle{Bold: true}
	cboConverterPara := widget.NewSelect([]string{"MP3", "WAV"}, nil)
	cboConverterPara.SetSelectedIndex(0)
	ctnConverterPara := container.NewVBox(lblConverterPara,cboConverterPara)
	flow.AddRow(ctnConverterPara)
	flow.Gap(ctnConverterPara, 0, 37)
	
	var lblInfo *widget.Label
	var txtResultado *widget.Entry
	
	btnConverter := widget.NewButton("Converter", func() {
		lblInfo.SetText("")
		txtResultado.SetText("")
		for id, row := range cv1.ListAll() {
			sEntrada := row.Data[0]
			sExtensao := filepath.Ext(sEntrada)
			sSaida := fmt.Sprintf("%s/%s.%s", filepath.Dir(sEntrada), strings.TrimSuffix(filepath.Base(sEntrada), sExtensao) , strings.ToLower(cboConverterPara.Selected))
			
			pathHome, _ := os.UserHomeDir()
						
			go func() {
				run := mgrun.New(GerarComando(sEntrada, sSaida))
				run.SetDir(pathHome)
				
				run.OnStderr(func(s string) {
					sFileInfo, _ := os.Stat(sEntrada)
					fyne.Do(func() {
						lblInfo.SetText(fmt.Sprintf("Convertendo %s...", sFileInfo.Name()))
						
						txtResultado.Text += s + "\n"
						txtResultado.Refresh()
					})
				})
				
				if err := run.Run(); err != nil {
					cv1.UpdateColumnItem(id, 1, "Não Convertido")
					fmt.Println(err)
				} else {
					cv1.UpdateColumnItem(id, 1, "Convertido")
				}
				
				fyne.Do(func() {
					lblInfo.SetText("Concluido")
				})
			}()
		}
	})
	flow.AddColumn(&layout.Spacer{}, btnConverter, &layout.Spacer{})
	
	lblInfo = widget.NewLabel("")
	flow.AddRow(lblInfo)
	
	txtResultado = widget.NewEntry()
	txtResultado.MultiLine = true
	txtResultado.Wrapping = fyne.TextWrapWord
	txtResultado.Disable()
	flow.AddRow(txtResultado)
	flow.Resize(txtResultado, w.Canvas().Size().Width - 7, 145)
	
	w.SetContent(flow.Container)
	w.ShowAndRun()
}
