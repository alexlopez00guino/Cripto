package main

import (
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/alexlopez00guino/Cripto/internal/types"
)

type MinerUI struct {
	app         *tview.Application
	hashrateView *tview.TextView
	blockTable  *tview.Table
	statusView  *tview.TextView
	miner       *Miner
	stop        chan struct{}
}

func NewMinerUI(miner *Miner) *MinerUI {
	app := tview.NewApplication()
	hashrateView := tview.NewTextView().
		SetTextColor(tcell.ColorGreen).
		SetDynamicColors(true).
		SetScrollable(false)
	hashrateView.SetBorder(true).SetTitle("Hashrate (H/s)").SetTitleColor(tcell.ColorBlue)

	blockTable := tview.NewTable().
		SetBorders(true).
		SetFixed(1, 0)
	blockTable.SetBorder(true).SetTitle("Últimos Bloques").SetTitleColor(tcell.ColorBlue)
	blockTable.SetCell(0, 0, tview.NewTableCell("Bloque").SetTextColor(tcell.ColorYellow).SetAttributes(tcell.AttrBold))
	blockTable.SetCell(0, 1, tview.NewTableCell("Hash").SetTextColor(tcell.ColorYellow).SetAttributes(tcell.AttrBold))
	blockTable.SetCell(0, 2, tview.NewTableCell("Tiempo").SetTextColor(tcell.ColorYellow).SetAttributes(tcell.AttrBold))

	statusView := tview.NewTextView().
		SetTextColor(tcell.ColorWhite).
		SetDynamicColors(true).
		SetScrollable(true)
	statusView.SetBorder(true).SetTitle("Estado").SetTitleColor(tcell.ColorBlue)

	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(hashrateView, 3, 1, false).
		AddItem(blockTable, 0, 2, false).
		AddItem(statusView, 0, 1, false)

	app.SetRoot(flex, true).SetFocus(flex)

	return &MinerUI{
		app:          app,
		hashrateView: hashrateView,
		blockTable:   blockTable,
		statusView:   statusView,
		miner:        miner,
		stop:         make(chan struct{}),
	}
}

func (ui *MinerUI) Start() {
	go ui.updateLoop()
	if err := ui.app.Run(); err != nil {
		panic(err)
	}
}

func (ui *MinerUI) Stop() {
	close(ui.stop)
	ui.app.Stop()
}

func (ui *MinerUI) updateLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ui.stop:
			return
		case <-ticker.C:
			ui.updateHashrate()
			ui.updateStatus()
		}
	}
}

func (ui *MinerUI) updateHashrate() {
	hashrate := atomic.LoadInt64(&ui.miner.hashrate)
	ui.hashrateView.SetText(fmt.Sprintf("[green]%.2f H/s", float64(hashrate)))
	ui.app.QueueUpdateDraw(func() {})
}

func (ui *MinerUI) updateStatus() {
	nonces := atomic.LoadInt64(&ui.miner.noncesTried)
	ui.statusView.SetText(fmt.Sprintf("Nonces probados: %d\nTiempo: %.2fs\nDificultad: %d", nonces, time.Since(time.Now()).Seconds(), 1))
	ui.app.QueueUpdateDraw(func() {})
}

func (ui *MinerUI) addBlock(block *types.Block, hash string) {
	ui.app.QueueUpdateDraw(func() {
		row := ui.blockTable.GetRowCount()
		ui.blockTable.SetCell(row, 0, tview.NewTableCell(strconv.Itoa(int(block.Header.Height))).SetTextColor(tcell.ColorGreen))
		ui.blockTable.SetCell(row, 1, tview.NewTableCell(hash[:16]+"...").SetTextColor(tcell.ColorWhite))
		ui.blockTable.SetCell(row, 2, tview.NewTableCell(time.Now().Format("15:04:05")).SetTextColor(tcell.Color(6)))
		if row > 5 {
			ui.blockTable.RemoveRow(1) // Keep only last 5
		}
	})
}