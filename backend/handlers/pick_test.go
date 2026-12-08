package handlers

import (
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"hadezbox/models"
)

func TestParseRecent(t *testing.T) {
	cases := map[string][]int{
		"":               {},
		"1,2,3":          {1, 2, 3},
		" 4 , x, -1,0,4": {4},
		"7,,8":           {7, 8},
	}
	for raw, want := range cases {
		if got := parseRecent(raw); !reflect.DeepEqual(got, want) {
			t.Errorf("parseRecent(%q) = %v, esperava %v", raw, got, want)
		}
	}
	long := ""
	for i := 1; i <= 80; i++ {
		long += "," + strconv.Itoa(i)
	}
	got := parseRecent(long)
	if len(got) != maxRecentPicks || got[0] != 1 || got[maxRecentPicks-1] != maxRecentPicks {
		t.Errorf("parseRecent deveria manter os %d primeiros IDs, devolveu %d", maxRecentPicks, len(got))
	}
}

func answersFrom(query string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/pick?"+query, nil)
	return c
}

func TestParseAnswersReadsQuestionnaire(t *testing.T) {
	a := parseAnswers(answersFrom("mood=suspense&time=short&discover=foreign&intensity=heavy&era=classic&avoid=27,53"))
	if a.Mood != "suspense" || a.Time != "short" || a.Discover != "foreign" || a.Intensity != "heavy" || a.Era != "classic" {
		t.Fatalf("respostas lidas errado: %+v", a)
	}
	if !reflect.DeepEqual(a.Avoid, []int{27, 53}) || a.Surprise {
		t.Fatalf("avoid/surprise lidos errado: %+v", a)
	}
}

func TestParseAnswersIgnoresUnknownValues(t *testing.T) {
	a := parseAnswers(answersFrom("mood=xyz&time=999&discover=tudo&intensity=max&era=futuro&avoid=a,b&surprise=sim"))
	if a.Mood != "" || a.Time != "" || a.Discover != "" || a.Intensity != "" || a.Era != "" || len(a.Avoid) != 0 || a.Surprise {
		t.Fatalf("valores inválidos deveriam virar \"sem resposta\": %+v", a)
	}
	if !parseAnswers(answersFrom("surprise=1")).Surprise {
		t.Fatal("surprise=1 deveria ligar o Surpreenda-me")
	}
}

func intPtr(v int) *int { return &v }

func TestNormalizePreferences(t *testing.T) {
	ok := []models.PickPreferences{
		{Era: "modern"}, {Era: "modern_open"}, {Era: "all"}, {Era: "classics"}, {Era: ""},
		{Era: "custom", YearFrom: intPtr(1960), YearTo: intPtr(1990), YearStrict: true},
		{Era: "custom", YearFrom: intPtr(2000)},
	}
	for _, p := range ok {
		if msg := normalizePreferences(&p, 2026); msg != "" {
			t.Errorf("%+v deveria ser aceito, veio %q", p, msg)
		}
	}
	bad := []models.PickPreferences{
		{Era: "futurista"},
		{Era: "custom"},
		{Era: "custom", YearFrom: intPtr(1990), YearTo: intPtr(1960)},
		{Era: "custom", YearFrom: intPtr(1500)},
		{Era: "custom", YearTo: intPtr(2100)},
	}
	for _, p := range bad {
		if msg := normalizePreferences(&p, 2026); msg == "" {
			t.Errorf("%+v deveria ser recusado", p)
		}
	}
	// Fora do modo personalizado, o intervalo é descartado (não vira restrição escondida).
	p := models.PickPreferences{Era: "modern", YearFrom: intPtr(1950), YearStrict: true}
	normalizePreferences(&p, 2026)
	if p.YearFrom != nil || p.YearStrict {
		t.Fatalf("intervalo deveria ser limpo fora do modo custom: %+v", p)
	}
	empty := models.PickPreferences{}
	normalizePreferences(&empty, 2026)
	if empty.Era != "all" {
		t.Fatalf("sem época, o padrão é \"all\", veio %q", empty.Era)
	}
}
