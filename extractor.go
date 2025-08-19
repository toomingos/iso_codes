package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"

	"github.com/oschwald/maxminddb-golang"
)

// ISOCodes represents extracted ISO codes from MaxMind database
type ISOCodes struct {
	Countries    map[string]CountryInfo    `json:"countries"`
	Subdivisions map[string]SubdivisionInfo `json:"subdivisions"`
	Cities       map[string]CityInfo        `json:"cities"`
}

// CountryInfo represents country information
type CountryInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// SubdivisionInfo represents subdivision/region information
type SubdivisionInfo struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CountryCode string `json:"country_code"`
}

// CityInfo represents city information
type CityInfo struct {
	Name             string `json:"name"`
	CountryCode      string `json:"country_code"`
	SubdivisionCode  string `json:"subdivision_code,omitempty"`
	SubdivisionName  string `json:"subdivision_name,omitempty"`
}

// Extractor handles ISO codes extraction from MaxMind database
type Extractor struct {
	db *GeoDB
}

// NewExtractor creates a new ISO codes extractor
func NewExtractor(db *GeoDB) *Extractor {
	return &Extractor{db: db}
}

// ExtractAll extracts all ISO codes by scanning through IP ranges
func (e *Extractor) ExtractAll() (*ISOCodes, error) {
	reader := e.db.GetReader()
	if reader == nil {
		return nil, fmt.Errorf("database not loaded")
	}

	fmt.Printf("Extracting ISO codes from MaxMind database...\n")
	
	codes := &ISOCodes{
		Countries:    make(map[string]CountryInfo),
		Subdivisions: make(map[string]SubdivisionInfo),
		Cities:       make(map[string]CityInfo),
	}

	// Sample IP ranges to extract codes from different regions
	// This is a representative sample, not exhaustive
	ipRanges := []string{
		// Major public DNS servers and well-known ranges
		"8.8.8.8",      // Google DNS (US)
		"1.1.1.1",      // Cloudflare DNS
		"208.67.222.222", // OpenDNS (US)
		"9.9.9.9",      // Quad9 DNS
		// Sample ranges from different continents
		"1.0.0.1",      // APNIC region
		"2.0.0.1",      // RIPE NCC region (Europe)
		"41.0.0.1",     // AfriNIC region (Africa)
		"177.0.0.1",    // LACNIC region (Latin America)
		"200.0.0.1",    // LACNIC region
		"85.255.255.1", // RIPE NCC
		"62.0.0.1",     // RIPE NCC
		"195.0.0.1",    // RIPE NCC
		"212.0.0.1",    // RIPE NCC
		"80.0.0.1",     // RIPE NCC
		"91.0.0.1",     // RIPE NCC
		"109.0.0.1",    // RIPE NCC
		"46.0.0.1",     // RIPE NCC
		"37.0.0.1",     // RIPE NCC
		"31.0.0.1",     // RIPE NCC
		"5.0.0.1",      // RIPE NCC
		"176.0.0.1",    // RIPE NCC
		"188.0.0.1",    // RIPE NCC
		"217.0.0.1",    // RIPE NCC
		"125.0.0.1",    // APNIC
		"202.0.0.1",    // APNIC
		"203.0.0.1",    // APNIC
		"210.0.0.1",    // APNIC
		"222.0.0.1",    // APNIC
		"58.0.0.1",     // APNIC
		"59.0.0.1",     // APNIC
		"60.0.0.1",     // APNIC
		"61.0.0.1",     // APNIC
		"116.0.0.1",    // APNIC
		"117.0.0.1",    // APNIC
		"118.0.0.1",    // APNIC
		"119.0.0.1",    // APNIC
		"120.0.0.1",    // APNIC
		"121.0.0.1",    // APNIC
		"122.0.0.1",    // APNIC
		"123.0.0.1",    // APNIC
		"124.0.0.1",    // APNIC
		"36.0.0.1",     // APNIC
		"49.0.0.1",     // APNIC
		"103.0.0.1",    // APNIC
		"110.0.0.1",    // APNIC
		"111.0.0.1",    // APNIC
		"112.0.0.1",    // APNIC
		"113.0.0.1",    // APNIC
		"114.0.0.1",    // APNIC
		"115.0.0.1",    // APNIC
	}

	// Add systematic scanning for better coverage
	for i := 1; i < 255; i += 8 {
		ipRanges = append(ipRanges, fmt.Sprintf("%d.0.0.1", i))
	}

	processed := 0
	for _, ipStr := range ipRanges {
		if err := e.extractFromIP(ipStr, codes, reader); err != nil {
			// Log error but continue
			fmt.Printf("Warning: Failed to extract from IP %s: %v\n", ipStr, err)
		}
		processed++
		if processed%100 == 0 {
			fmt.Printf("Processed %d IP samples...\n", processed)
		}
	}

	fmt.Printf("Extraction complete. Found %d countries, %d subdivisions, %d cities\n",
		len(codes.Countries), len(codes.Subdivisions), len(codes.Cities))

	return codes, nil
}

func (e *Extractor) extractFromIP(ipStr string, codes *ISOCodes, reader *maxminddb.Reader) error {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return fmt.Errorf("invalid IP: %s", ipStr)
	}

	record := struct {
		Country struct {
			ISOCode string `maxminddb:"iso_code"`
			Names   struct {
				En string `maxminddb:"en"`
			} `maxminddb:"names"`
		} `maxminddb:"country"`
		Subdivisions []struct {
			ISOCode string `maxminddb:"iso_code"`
			Names   struct {
				En string `maxminddb:"en"`
			} `maxminddb:"names"`
		} `maxminddb:"subdivisions"`
		City struct {
			Names struct {
				En string `maxminddb:"en"`
			} `maxminddb:"names"`
		} `maxminddb:"city"`
	}{}

	if err := reader.Lookup(ip, &record); err != nil {
		return err
	}

	// Extract country
	if record.Country.ISOCode != "" {
		countryCode := strings.ToLower(record.Country.ISOCode)
		if _, exists := codes.Countries[countryCode]; !exists {
			codes.Countries[countryCode] = CountryInfo{
				Code: countryCode,
				Name: record.Country.Names.En,
			}
		}

		// Extract subdivisions
		for _, subdivision := range record.Subdivisions {
			if subdivision.ISOCode != "" && subdivision.Names.En != "" {
				key := fmt.Sprintf("%s-%s", countryCode, subdivision.ISOCode)
				if _, exists := codes.Subdivisions[key]; !exists {
					codes.Subdivisions[key] = SubdivisionInfo{
						Code:        subdivision.ISOCode,
						Name:        subdivision.Names.En,
						CountryCode: countryCode,
					}
				}
			}
		}

		// Extract cities
		if record.City.Names.En != "" {
			cityKey := fmt.Sprintf("%s-%s", countryCode, record.City.Names.En)
			if _, exists := codes.Cities[cityKey]; !exists {
				cityInfo := CityInfo{
					Name:        record.City.Names.En,
					CountryCode: countryCode,
				}

				if len(record.Subdivisions) > 0 && record.Subdivisions[0].ISOCode != "" {
					cityInfo.SubdivisionCode = record.Subdivisions[0].ISOCode
					cityInfo.SubdivisionName = record.Subdivisions[0].Names.En
				}

				codes.Cities[cityKey] = cityInfo
			}
		}
	}

	return nil
}

// SaveToJSON saves ISO codes to JSON file
func (e *Extractor) SaveToJSON(codes *ISOCodes, filename string) error {
	data, err := json.MarshalIndent(codes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	fmt.Printf("Saved ISO codes to %s\n", filename)
	return nil
}

// SaveToCSV saves ISO codes to separate CSV files
func (e *Extractor) SaveToCSV(codes *ISOCodes, prefix string) error {
	// Save countries
	if err := e.saveCountriesToCSV(codes.Countries, prefix+"countries.csv"); err != nil {
		return err
	}

	// Save subdivisions
	if err := e.saveSubdivisionsToCSV(codes.Subdivisions, prefix+"subdivisions.csv"); err != nil {
		return err
	}

	// Save cities
	if err := e.saveCitiesToCSV(codes.Cities, prefix+"cities.csv"); err != nil {
		return err
	}

	return nil
}

func (e *Extractor) saveCountriesToCSV(countries map[string]CountryInfo, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"code", "name"}); err != nil {
		return err
	}

	// Sort by country code for consistent output
	var codes []string
	for code := range countries {
		codes = append(codes, code)
	}
	sort.Strings(codes)

	// Write data
	for _, code := range codes {
		country := countries[code]
		if err := writer.Write([]string{country.Code, country.Name}); err != nil {
			return err
		}
	}

	fmt.Printf("Saved countries to %s\n", filename)
	return nil
}

func (e *Extractor) saveSubdivisionsToCSV(subdivisions map[string]SubdivisionInfo, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"code", "name", "country_code"}); err != nil {
		return err
	}

	// Sort by key for consistent output
	var keys []string
	for key := range subdivisions {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// Write data
	for _, key := range keys {
		subdivision := subdivisions[key]
		if err := writer.Write([]string{subdivision.Code, subdivision.Name, subdivision.CountryCode}); err != nil {
			return err
		}
	}

	fmt.Printf("Saved subdivisions to %s\n", filename)
	return nil
}

func (e *Extractor) saveCitiesToCSV(cities map[string]CityInfo, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	if err := writer.Write([]string{"name", "country_code", "subdivision_code", "subdivision_name"}); err != nil {
		return err
	}

	// Sort by key for consistent output
	var keys []string
	for key := range cities {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// Write data
	for _, key := range keys {
		city := cities[key]
		if err := writer.Write([]string{city.Name, city.CountryCode, city.SubdivisionCode, city.SubdivisionName}); err != nil {
			return err
		}
	}

	fmt.Printf("Saved cities to %s\n", filename)
	return nil
}