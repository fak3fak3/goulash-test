package rsmp

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestReadArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	part, err := writer.Create("sample.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, err = part.Write([]byte(`<Файл>
<Документ><ОргВклМСП ИННЮЛ="1234567890" НаимОрг="Тест" ОГРН="1234567890123"/>
<СведМН КодРегион="33"><Город Тип="г." Наим="Владимир"/></СведМН><СвОКВЭД><СвОКВЭДОсн КодОКВЭД="46.31"/></СвОКВЭД></Документ>
<Документ><ОргВклМСП ИННЮЛ="9876543210"/><СвОКВЭД><СвОКВЭДОсн КодОКВЭД="46.30"/></СвОКВЭД></Документ>
</Файл>`))
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	var records []Company
	err = ReadArchive(path, "46.31", func(company Company) error {
		records = append(records, company)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].INN != "1234567890" || records[0].RegionCode != "33" || records[0].Name != "Тест" {
		t.Fatalf("unexpected records: %+v", records)
	}
	records = nil
	if err := ReadVladimirCompanies(path, func(company Company) error {
		records = append(records, company)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].City != "Владимир" {
		t.Fatalf("unexpected Vladimir records: %+v", records)
	}
}
