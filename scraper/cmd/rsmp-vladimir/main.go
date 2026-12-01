package main

import (
	"encoding/csv"
	"flag"
	"log"
	"os"

	"goulash/scraper/external/rsmp"
)

func main() {
	archive := flag.String("archive", "", "path to the FNS registry ZIP")
	flag.Parse()
	if *archive == "" {
		log.Fatal("-archive is required")
	}
	output := csv.NewWriter(os.Stdout)
	err := rsmp.ReadVladimirCompanies(*archive, func(company rsmp.Company) error {
		return output.Write([]string{company.INN, company.Name, company.OGRN, company.RegionCode, "Владимир", company.MainOKVED, company.RegistryDate})
	})
	if err != nil {
		log.Fatal(err)
	}
	output.Flush()
	if err := output.Error(); err != nil {
		log.Fatal(err)
	}
}
