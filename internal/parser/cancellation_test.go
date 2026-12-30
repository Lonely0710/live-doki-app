package parser

import (
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
)

func TestTwoCancelledDatesAndNoOtherStops(t *testing.T) {
	const title = "「King Gnu CEN+RAL Tour 2026」上海公演中止のお知らせ"
	const text = "2026年6月13日・14日に開催を予定しておりました「King Gnu CEN+RAL Tour 2026」上海公演につきまして、やむを得ない諸事情により開催を中止させていただくこととなりました。"
	e := Event{Date: domain.Date{Year: 2026, Month: time.June, Day: 13}, Tour: "King Gnu CEN+RAL Tour 2026", Line: "6/13(土) 上海 TBA"}
	for _, day := range []int{13, 14, 15} {
		e.Date.Day = day
		if ok := CancellationLine(e, title, text) != ""; ok != (day < 15) {
			t.Fatal(day)
		}
	}
	e.Date.Day = 13
	for _, bad := range []string{strings.Replace(text, "上海", "台北", 1), strings.Replace(text, "2026年", "2025年", 1), strings.Replace(text, "6月", "7月", 1), strings.Replace(text, "Tour 2026", "Tour 2027", 1), strings.Replace(text, "開催を中止", "受付を中止", 1)} {
		if CancellationLine(e, title, bad) != "" {
			t.Fatal(bad)
		}
	}
	e.Line = "6/13(土) 東京 TBA"
	if CancellationLine(e, title, text) != "" {
		t.Fatal("other city")
	}
}
