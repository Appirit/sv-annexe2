// Accès daté aux tables de l'annexe 2 (écrit à la main : models.go est généré par a2json)

package annexe2

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"time"
)

// TableID : identifiant d'une table, égal à sa clé dans le JSON a2json
type TableID string

const (
	TabT1     TableID = "t1"
	TabT1_1   TableID = "t1.1"
	TabT2     TableID = "t2"
	TabT2bis  TableID = "t2bis"
	TabT2ter  TableID = "t2ter"
	TabT3     TableID = "t3"
	TabT3Age  TableID = "t3age"
	TabT4     TableID = "t4"
	TabT4ter  TableID = "t4ter"
	TabT6     TableID = "t6"
	TabT7     TableID = "t7"
	TabT12    TableID = "t12"
	TabT14_1  TableID = "t14.1"
	TabT15_3  TableID = "t15.3"
	TabT17ter TableID = "t17ter"
	TabT19    TableID = "t19"
	TabT21_x  TableID = "t21.x"
	TabT23    TableID = "t23"
	TabT30    TableID = "t30"
	TabT52    TableID = "t52"
	TabT55    TableID = "t55"
	TabT60    TableID = "t60"
	TabT70    TableID = "t70"
)

// Entry : valeur d'une table pour un code acte, à une date donnée.
//
// Type de Value selon la table :
//   - TabT1 *T1, TabT3Age *Ages, TabT4 *T4, TabT7 *T7
//   - TabT1_1 T1_1 (ligne en vigueur)
//   - TabT4ter []T4ter (ligne en vigueur pour chaque groupe de spécialités)
//   - TabT2, TabT6 []int ; TabT3 []bool (ordre de T3Quals) ; TabT12 []string
//   - TabT2ter, TabT14_1, TabT17ter, TabT19, TabT30 bool (toujours true : présence du code)
//   - TabT2bis, TabT15_3, TabT21_x, TabT23, TabT52, TabT55, TabT60, TabT70 : tranche des lignes de la table
type Entry struct {
	Table TableID
	Code  string
	Value any
}

// Source : provenance du JSON produit par a2json
type Source interface {
	ReadJSON() ([]byte, error)
}

// File : JSON lu sur disque
type File string

func (f File) ReadJSON() ([]byte, error) { return os.ReadFile(string(f)) }

// JSON : JSON déjà en mémoire
type JSON []byte

func (j JSON) ReadJSON() ([]byte, error) { return j, nil }

// embeddedPath : JSON embarqué dans le binaire, à déposer par a2json avant compilation
const embeddedPath = "data/annexe2.json"

//go:embed data/*
var dataFS embed.FS

type embedded struct{}

func (embedded) ReadJSON() ([]byte, error) {
	b, err := dataFS.ReadFile(embeddedPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("annexe2 : %s non embarqué (le générer avec a2json -o puis recompiler)", embeddedPath)
	}
	return b, err
}

// Embedded : JSON embarqué dans le module (data/annexe2.json)
var Embedded Source = embedded{}

// Store : référentiel annexe 2 en lecture seule, interrogé à une date
type Store struct {
	idx     Index
	codes   []string // codes triés, pour un List déterministe
	version string
}

// Open charge le JSON a2json ; la version est l'empreinte SHA-256 du contenu
func Open(src Source) (*Store, error) {
	b, err := src.ReadJSON()
	if err != nil {
		return nil, err
	}
	var idx Index
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, fmt.Errorf("annexe2 : %w", err)
	}
	sum := sha256.Sum256(b)
	return NewStore(idx, "sha256:"+hex.EncodeToString(sum[:6])), nil
}

// NewStore construit un Store depuis un index déjà chargé (ex. annexe2.Load)
func NewStore(idx Index, version string) *Store {
	codes := make([]string, 0, len(idx))
	for c := range idx {
		codes = append(codes, c)
	}
	slices.Sort(codes)
	return &Store{idx: idx, codes: codes, version: version}
}

// Version : version des données, à tracer dans chaque facture
func (s *Store) Version() string { return s.version }

// Act : toutes les données d'un code valide à la date
func (s *Store) Act(code string, at time.Time) (*Act, bool) {
	a := s.idx[code]
	if a == nil || !valid(a, day(at)) {
		return nil, false
	}
	return a, true
}

// Lookup : valeur de la table t pour le code, à la date at
func (s *Store) Lookup(t TableID, code string, at time.Time) (Entry, bool) {
	d := day(at)
	a := s.idx[code]
	if a == nil || !valid(a, d) {
		return Entry{}, false
	}
	v, ok := value(t, a, d)
	if !ok {
		return Entry{}, false
	}
	return Entry{Table: t, Code: code, Value: v}, true
}

// List : tous les codes présents dans la table t à la date at, triés par code
func (s *Store) List(t TableID, at time.Time) []Entry {
	d := day(at)
	var out []Entry
	for _, c := range s.codes {
		a := s.idx[c]
		if !valid(a, d) {
			continue
		}
		if v, ok := value(t, a, d); ok {
			out = append(out, Entry{Table: t, Code: c, Value: v})
		}
	}
	return out
}

// day : date au format ISO du JSON (AAAA-MM-JJ), comparable comme chaîne
func day(at time.Time) string { return at.Format(time.DateOnly) }

// valid : un code dont la T1 est échue n'existe plus, dans aucune table
func valid(a *Act, d string) bool {
	return a.T1 == nil || a.T1.End == "" || d <= a.T1.End
}

// value : extrait la table t d'un acte, filtrée à la date d quand la table est datée
func value(t TableID, a *Act, d string) (any, bool) {
	switch t {
	case TabT1:
		return a.T1, a.T1 != nil
	case TabT1_1:
		return currentT1_1(a.T1_1, d)
	case TabT2:
		return a.T2, len(a.T2) > 0
	case TabT2bis:
		return a.T2bis, len(a.T2bis) > 0
	case TabT2ter:
		return true, a.T2ter
	case TabT3:
		return a.T3, len(a.T3) > 0
	case TabT3Age:
		return a.T3Age, a.T3Age != nil
	case TabT4:
		return a.T4, a.T4 != nil
	case TabT4ter:
		r := currentT4ter(a.T4ter, d)
		return r, len(r) > 0
	case TabT6:
		return a.T6, len(a.T6) > 0
	case TabT7:
		return a.T7, a.T7 != nil
	case TabT12:
		return a.T12, len(a.T12) > 0
	case TabT14_1:
		return true, a.T14_1
	case TabT15_3:
		return a.T15_3, len(a.T15_3) > 0
	case TabT17ter:
		return true, a.T17ter
	case TabT19:
		return true, a.T19
	case TabT21_x:
		return a.T21_x, len(a.T21_x) > 0
	case TabT23:
		return a.T23, len(a.T23) > 0
	case TabT30:
		return true, a.T30
	case TabT52:
		return a.T52, len(a.T52) > 0
	case TabT55:
		return a.T55, len(a.T55) > 0
	case TabT60:
		return a.T60, len(a.T60) > 0
	case TabT70:
		return a.T70, len(a.T70) > 0
	}
	return nil, false
}

// currentT1_1 : ligne dont la date d'effet est la plus récente sans dépasser d
func currentT1_1(rows []T1_1, d string) (T1_1, bool) {
	var best T1_1
	found := false
	for _, r := range rows {
		if r.DateDEffet <= d && (!found || r.DateDEffet > best.DateDEffet) {
			best, found = r, true
		}
	}
	return best, found
}

// currentT4ter : pour chaque groupe de spécialités, la ligne en vigueur à la date d
func currentT4ter(rows []T4ter, d string) []T4ter {
	best := map[string]int{} // groupe -> indice dans rows
	var order []string
	for i, r := range rows {
		if r.Date > d {
			continue
		}
		k := fmt.Sprint(r.SpeNot, r.Spe)
		j, ok := best[k]
		if !ok {
			order = append(order, k)
		}
		if !ok || r.Date > rows[j].Date {
			best[k] = i
		}
	}
	out := make([]T4ter, 0, len(order))
	for _, k := range order {
		out = append(out, rows[best[k]])
	}
	return out
}
