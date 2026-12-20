package annexe2

import (
	"strings"
	"testing"
	"time"
)

const sample = `{
  "C":   {"t1": {"text": "Consultation", "support": true, "affine": false, "ori": "N"},
          "t4ter": [{"date": "2020-01-01", "tx": 70}, {"date": "2024-01-01", "tx": 60},
                    {"date": "2021-01-01", "spe": [1], "tx": 100}],
          "t19": true},
  "OLD": {"t1": {"text": "Ancien", "support": true, "affine": false, "ori": "N", "end": "2022-12-31"},
          "t19": true},
  "V":   {"t6": [1, 22]}
}`

func date(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(JSON(sample))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLookupT1(t *testing.T) {
	s := open(t)
	e, ok := s.Lookup(TabT1, "C", date("2025-06-01"))
	if !ok || e.Value.(*T1).Text != "Consultation" {
		t.Fatalf("T1 C : %v %v", e, ok)
	}
	if _, ok := s.Lookup(TabT1, "ABSENT", date("2025-06-01")); ok {
		t.Fatal("code absent trouvé")
	}
}

func TestEndOfValidity(t *testing.T) {
	s := open(t)
	if _, ok := s.Lookup(TabT19, "OLD", date("2022-12-31")); !ok {
		t.Fatal("OLD doit exister le dernier jour")
	}
	if _, ok := s.Lookup(TabT19, "OLD", date("2023-01-01")); ok {
		t.Fatal("OLD ne doit plus exister après sa fin de validité")
	}
}

func TestT4terCurrentRows(t *testing.T) {
	s := open(t)
	cases := []struct {
		at   string
		want []int // taux attendus, dans l'ordre des groupes
	}{
		{"2019-06-01", nil},
		{"2020-06-01", []int{70}},
		{"2022-06-01", []int{70, 100}},
		{"2025-06-01", []int{60, 100}},
	}
	for _, c := range cases {
		e, ok := s.Lookup(TabT4ter, "C", date(c.at))
		var got []int
		if ok {
			for _, r := range e.Value.([]T4ter) {
				got = append(got, *r.Tx)
			}
		}
		if len(got) != len(c.want) {
			t.Fatalf("%s : %v, attendu %v", c.at, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%s : %v, attendu %v", c.at, got, c.want)
			}
		}
	}
}

func TestList(t *testing.T) {
	s := open(t)
	es := s.List(TabT19, date("2022-06-01"))
	if len(es) != 2 || es[0].Code != "C" || es[1].Code != "OLD" {
		t.Fatalf("List T19 2022 : %v", es)
	}
	if es := s.List(TabT19, date("2024-06-01")); len(es) != 1 {
		t.Fatalf("List T19 2024 : %v", es)
	}
}

func TestVersion(t *testing.T) {
	if v := open(t).Version(); !strings.HasPrefix(v, "sha256:") || len(v) != len("sha256:")+12 {
		t.Fatalf("version %q", v)
	}
}

func TestEmbeddedMissing(t *testing.T) {
	if _, err := dataFS.ReadFile(embeddedPath); err == nil {
		t.Skip("JSON embarqué présent")
	}
	if _, err := Open(Embedded); err == nil || !strings.Contains(err.Error(), "a2json") {
		t.Fatalf("erreur attendue, obtenu %v", err)
	}
}
