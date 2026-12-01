package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"goulash/scraper/external/rsmp"
)

func main() {
	archive := flag.String("archive", "", "path to the FNS registry ZIP")
	activity := flag.String("okved", "46.3", "main OKVED code or parent group")
	flag.Parse()
	if *archive == "" || *activity == "" {
		log.Fatal("-archive and -okved must be set")
	}
	output := json.NewEncoder(os.Stdout)
	err := rsmp.ReadArchive(*archive, *activity, func(company rsmp.Company) error {
		return output.Encode(company)
	})
	if err != nil {
		log.Fatal(err)
	}
}
