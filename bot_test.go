package main

import (
	"strings"
	"testing"
)

func TestDialogMemory(t *testing.T) {
	var h []turn
	for i := 0; i < maxTurns+2; i++ {
		h = remember(h, turn{Q: string(rune('a' + i)), A: "x"})
	}
	if len(h) != maxTurns || h[0].Q != "c" {
		t.Fatalf("want last %d turns starting at c, got %v", maxTurns, h)
	}
	p := buildPrompt(h[:1], "а подробнее?")
	if !strings.Contains(p, "Вопрос: c\nОтвет: x") || !strings.HasSuffix(p, "Вопрос: а подробнее?") {
		t.Fatal(p)
	}
	if strings.Contains(buildPrompt(nil, "q"), "Предыдущий диалог") {
		t.Fatal("empty history must not add a dialog block")
	}
}
