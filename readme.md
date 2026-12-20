# Annexe 2

Référentiel de l'annexe 2 SESAM-Vitale, lu depuis le JSON produit par `a2json` (projet `a2tables`).

## Structure

- `models.go` : structures du JSON et `Load(path) (Index, error)`. **Généré** par `a2json -go`, ne pas éditer
- `store.go` : `Store`, accès daté aux tables (écrit à la main)
- `data/` : JSON embarqué dans le binaire (`data/annexe2.json`, à déposer avant compilation)
- `examples/simple` : exemple d'utilisation

## Usage

```go
import "github.com/Appirit/sv-annexe2.git"

ref, err := annexe2.Open(annexe2.Embedded)          // JSON embarqué (data/annexe2.json)
ref, err := annexe2.Open(annexe2.File("annexe2.json")) // ou fichier externe

e, ok := ref.Lookup(annexe2.TabT4, "C", time.Now())  // e.Value.(*annexe2.T4)
es := ref.List(annexe2.TabT19, time.Now())
ref.Version()                                        // "sha256:…", à tracer dans la facture
```

Règles de date :

- un code dont la T1 est échue (`end`) n'existe plus, dans aucune table ;
- `TabT4ter` renvoie, pour chaque groupe de spécialités, la ligne en vigueur ;
- `TabT1_1` renvoie la ligne dont la date d'effet est la plus récente.

Le type de `Entry.Value` selon la table est documenté sur `Entry` dans `store.go`.

## Mettre à jour les données

```
a2json -o <env-sesam-Vitale>\annexe2\data\annexe2.json
```

Puis recompiler les binaires qui embarquent le JSON (vitaleng).

## Depuis un autre module local

```
require github.com/Appirit/sv-annexe2.git v0.0.0
replace github.com/Appirit/sv-annexe2.git => ../annexe2
```
