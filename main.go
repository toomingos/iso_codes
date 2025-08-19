package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	var (
		licenseKey   = flag.String("license", "", "MaxMind license key (required)")
		downloadPath = flag.String("path", "./data", "Path to download and store database")
		outputFormat = flag.String("format", "json", "Output format: json, csv, or both")
		outputPrefix = flag.String("output", "iso_codes", "Output filename prefix")
		useExisting  = flag.String("use-existing", "", "Use existing database file instead of downloading")
		help         = flag.Bool("help", false, "Show help")
	)

	flag.Parse()

	if *help {
		printHelp()
		return
	}

	// Validate required parameters
	if *useExisting == "" && *licenseKey == "" {
		fmt.Fprintf(os.Stderr, "Error: MaxMind license key is required (use -license flag) unless using existing database (-use-existing)\n\n")
		printHelp()
		os.Exit(1)
	}

	if *outputFormat != "json" && *outputFormat != "csv" && *outputFormat != "both" {
		fmt.Fprintf(os.Stderr, "Error: Invalid output format. Must be 'json', 'csv', or 'both'\n\n")
		printHelp()
		os.Exit(1)
	}

	// Create GeoDB instance
	geoDB, err := NewGeoDB(*licenseKey, *downloadPath, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating GeoDB: %v\n", err)
		os.Exit(1)
	}
	defer geoDB.Close()

	// Load database
	if *useExisting != "" {
		fmt.Printf("Loading existing database from: %s\n", *useExisting)
		if err := geoDB.LoadFromFile(*useExisting); err != nil {
			fmt.Fprintf(os.Stderr, "Error loading existing database: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Printf("Downloading and loading MaxMind database...\n")
		if err := geoDB.Update(); err != nil {
			fmt.Fprintf(os.Stderr, "Error updating database: %v\n", err)
			os.Exit(1)
		}
	}

	// Create extractor
	extractor := NewExtractor(geoDB)

	// Extract ISO codes
	codes, err := extractor.ExtractAll()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting ISO codes: %v\n", err)
		os.Exit(1)
	}

	// Save output based on format
	switch *outputFormat {
	case "json":
		filename := *outputPrefix + ".json"
		if err := extractor.SaveToJSON(codes, filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving JSON: %v\n", err)
			os.Exit(1)
		}

	case "csv":
		if err := extractor.SaveToCSV(codes, *outputPrefix+"_"); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving CSV: %v\n", err)
			os.Exit(1)
		}

	case "both":
		// Save JSON
		filename := *outputPrefix + ".json"
		if err := extractor.SaveToJSON(codes, filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving JSON: %v\n", err)
			os.Exit(1)
		}

		// Save CSV
		if err := extractor.SaveToCSV(codes, *outputPrefix+"_"); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving CSV: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf("\nISO codes extraction completed successfully!\n")
	fmt.Printf("Summary:\n")
	fmt.Printf("  Countries: %d\n", len(codes.Countries))
	fmt.Printf("  Subdivisions: %d\n", len(codes.Subdivisions))
	fmt.Printf("  Cities: %d\n", len(codes.Cities))

	// Print output files created
	fmt.Printf("\nOutput files:\n")
	switch *outputFormat {
	case "json":
		fmt.Printf("  %s.json\n", *outputPrefix)
	case "csv":
		fmt.Printf("  %s_countries.csv\n", *outputPrefix)
		fmt.Printf("  %s_subdivisions.csv\n", *outputPrefix)
		fmt.Printf("  %s_cities.csv\n", *outputPrefix)
	case "both":
		fmt.Printf("  %s.json\n", *outputPrefix)
		fmt.Printf("  %s_countries.csv\n", *outputPrefix)
		fmt.Printf("  %s_subdivisions.csv\n", *outputPrefix)
		fmt.Printf("  %s_cities.csv\n", *outputPrefix)
	}
}

func printHelp() {
	fmt.Printf("ISO Codes Extractor - Extract ISO country, subdivision, and city codes from MaxMind GeoLite2 database\n\n")
	fmt.Printf("Usage:\n")
	fmt.Printf("  %s -license YOUR_LICENSE_KEY [options]\n\n", filepath.Base(os.Args[0]))
	fmt.Printf("  OR\n\n")
	fmt.Printf("  %s -use-existing path/to/database.mmdb [options]\n\n", filepath.Base(os.Args[0]))
	
	fmt.Printf("Required (choose one):\n")
	fmt.Printf("  -license string    MaxMind license key for downloading GeoLite2 database\n")
	fmt.Printf("  -use-existing string  Use existing .mmdb database file instead of downloading\n\n")
	
	fmt.Printf("Options:\n")
	fmt.Printf("  -path string       Path to download and store database (default \"./data\")\n")
	fmt.Printf("  -format string     Output format: json, csv, or both (default \"json\")\n")
	fmt.Printf("  -output string     Output filename prefix (default \"iso_codes\")\n")
	fmt.Printf("  -help             Show this help message\n\n")
	
	fmt.Printf("Examples:\n")
	fmt.Printf("  # Download database and extract to JSON\n")
	fmt.Printf("  %s -license YOUR_LICENSE_KEY\n\n", filepath.Base(os.Args[0]))
	
	fmt.Printf("  # Use existing database file and save as CSV\n")
	fmt.Printf("  %s -use-existing ./GeoLite2-City.mmdb -format csv\n\n", filepath.Base(os.Args[0]))
	
	fmt.Printf("  # Extract to both JSON and CSV with custom output names\n")
	fmt.Printf("  %s -license YOUR_LICENSE_KEY -format both -output my_iso_codes\n\n", filepath.Base(os.Args[0]))
	
	fmt.Printf("Output Files:\n")
	fmt.Printf("  JSON format: Creates a single JSON file with all data\n")
	fmt.Printf("  CSV format: Creates separate files for countries, subdivisions, and cities\n")
	fmt.Printf("  Both format: Creates all of the above\n\n")
	
	fmt.Printf("Note: You need a free MaxMind account to get a license key.\n")
	fmt.Printf("Sign up at: https://www.maxmind.com/en/geolite2/signup\n")
}