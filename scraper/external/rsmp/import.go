package rsmp

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

type Company struct {
	INN          string `json:"inn" xml:"ИННЮЛ,attr"`
	Name         string `json:"name" xml:"НаимОрг,attr"`
	OGRN         string `json:"ogrn" xml:"ОГРН,attr"`
	City         string `json:"city,omitempty" xml:"-"`
	RegionCode   string `json:"region_code" xml:"-"`
	MainOKVED    string `json:"main_okved" xml:"-"`
	RegistryDate string `json:"registry_date" xml:"-"`
}

type document struct {
	Date     string  `xml:"ДатаСост,attr"`
	Company  Company `xml:"ОргВклМСП"`
	Location struct {
		Code string `xml:"КодРегион,attr"`
		City struct {
			Name string `xml:"Наим,attr"`
		} `xml:"Город"`
	} `xml:"СведМН"`
	MainActivity struct {
		Code string `xml:"КодОКВЭД,attr"`
	} `xml:"СвОКВЭД>СвОКВЭДОсн"`
}

func ReadArchive(path, activity string, emit func(Company) error) error {
	return readArchive(path, func(record document) bool {
		code := record.MainActivity.Code
		return record.Company.INN != "" && (code == activity || strings.HasPrefix(code, activity+"."))
	}, emit)
}

func ReadVladimirCompanies(path string, emit func(Company) error) error {
	return readArchive(path, matchesVladimir, emit)
}

func matchesVladimir(record document) bool {
	return record.Company.INN != "" && record.Location.Code == "33" &&
		strings.EqualFold(strings.TrimSpace(record.Location.City.Name), "Владимир")
}

func readArchive(path string, match func(document) bool, emit func(Company) error) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer archive.Close()

	foundXML := false
	for _, part := range archive.File {
		if !strings.EqualFold(filepath.Ext(part.Name), ".xml") {
			continue
		}
		foundXML = true
		if err := readPart(part, match, emit); err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
	}
	if !foundXML {
		return fmt.Errorf("archive contains no XML files")
	}
	return nil
}

func readPart(part *zip.File, match func(document) bool, emit func(Company) error) error {
	reader, err := part.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	decoder := xml.NewDecoder(reader)
	decoder.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(label, "windows-1251") {
			return charmap.Windows1251.NewDecoder().Reader(input), nil
		}
		return nil, fmt.Errorf("unsupported XML encoding %q", label)
	}

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Документ" {
			continue
		}
		var record document
		if err := decoder.DecodeElement(&record, &start); err != nil {
			return err
		}
		if !match(record) {
			continue
		}
		record.Company.MainOKVED = record.MainActivity.Code
		record.Company.City = record.Location.City.Name
		record.Company.RegionCode = record.Location.Code
		record.Company.RegistryDate = record.Date
		if err := emit(record.Company); err != nil {
			return err
		}
	}
}
