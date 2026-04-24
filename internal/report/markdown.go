package report

import (
	"errors"
	"fmt"
	"strings"
)

type MarkdownReport struct {
	ReportName      string      `json:"reportName"`
	EnglishName     string      `json:"englishName"`
	Title           string      `json:"title"`
	Subtitle        string      `json:"subtitle"`
	Address         string      `json:"address"`
	ResolvedAddress string      `json:"resolvedAddress"`
	Coordinates     Coordinates `json:"coordinates"`
	Markdown        string      `json:"markdown"`
	Sources         []string    `json:"sources"`
	Disclaimers     []string    `json:"disclaimers"`
}

func (r *MarkdownReport) Normalize() {
	if r.ReportName == "" {
		r.ReportName = DefaultReportName
	}
	if r.EnglishName == "" {
		r.EnglishName = DefaultEnglishName
	}
	if r.Title == "" {
		r.Title = fmt.Sprintf("%s %s", r.ResolvedAddress, r.ReportName)
	}
	if r.Subtitle == "" {
		r.Subtitle = "相場・水害・街のルール・生活利便・将来性を3分で確認"
	}
	r.Markdown = strings.TrimSpace(r.Markdown)
	r.Sources = normalizeStrings(r.Sources)
	if len(r.Sources) == 0 {
		r.Sources = []string{
			"MLIT 不動産情報ライブラリ API",
			"国土数値情報・都市計画 GIS データ",
		}
	}
	r.Disclaimers = normalizeStrings(r.Disclaimers)
	if len(r.Disclaimers) == 0 {
		r.Disclaimers = []string{
			"これは短時間の一次確認用レポートです。",
			"最終判断の前に現地確認と公的資料の再確認をしてください。",
		}
	}
}

func (r MarkdownReport) Validate() error {
	if strings.TrimSpace(r.Address) == "" {
		return errors.New("report.address is required")
	}
	if strings.TrimSpace(r.Markdown) == "" {
		return errors.New("report.markdown is required")
	}
	return nil
}
