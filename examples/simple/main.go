package main

import (
	"flag"
	"fmt"
	"log"

	annexe2 "github.com/Appirit/sv-annexe2.git"
)

func main() {
	path := flag.String("f", `../../data/annexe2.json`, "JSON de l'annexe 2 produit par a2json")
	code := flag.String("code", "C", "code acte à afficher")
	flag.Parse()

	idx, err := annexe2.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	act, ok := idx[*code]
	if !ok {
		log.Fatalf("code %q absent de l'annexe 2", *code)
	}
	if act.T1 != nil {
		fmt.Printf("%s : %s\n", *code, act.T1.Text)
	}
	fmt.Printf("%d codes chargés\n", len(idx))
}
