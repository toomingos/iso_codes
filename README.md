# ISO Codes Extractor

A Go tool that downloads the MaxMind GeoLite2 database and extracts ISO country codes, subdivision codes, and city names.

## Features

- Downloads MaxMind GeoLite2-City database automatically
- Extracts ISO country codes (e.g., "us", "ca", "gb")
- Extracts subdivision/region codes and names (e.g., states, provinces)
- Extracts city names with their country and subdivision associations
- Outputs data in JSON or CSV format
- Can work with existing database files
- Thread-safe database operations

## Prerequisites

You need a free MaxMind account and license key:
1. Sign up at [MaxMind GeoLite2](https://www.maxmind.com/en/geolite2/signup)
2. Generate a license key in your account dashboard
3. Use the license key with this tool

## Installation

```bash
git clone https://github.com/toomingos/iso_codes.git
cd iso_codes
go mod tidy
go build
```

## Usage

### Basic Usage

```bash
# Extract to JSON (default)
./iso_codes -license YOUR_LICENSE_KEY

# Extract to CSV files
./iso_codes -license YOUR_LICENSE_KEY -format csv

# Extract to both JSON and CSV
./iso_codes -license YOUR_LICENSE_KEY -format both
```

### Advanced Usage

```bash
# Use existing database file
./iso_codes -use-existing /path/to/GeoLite2-City.mmdb -format csv

# Custom download path and output names
./iso_codes -license YOUR_LICENSE_KEY -path ./databases -output my_codes -format both

# Get help
./iso_codes -help
```

## Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-license` | MaxMind license key (required unless using `-use-existing`) | |
| `-use-existing` | Path to existing .mmdb database file | |
| `-path` | Directory to download/store database | `./data` |
| `-format` | Output format: `json`, `csv`, or `both` | `json` |
| `-output` | Output filename prefix | `iso_codes` |
| `-help` | Show help message | |

## Output Files

### JSON Format
- `iso_codes.json` - Single file containing all extracted data

### CSV Format
- `iso_codes_countries.csv` - Country codes and names
- `iso_codes_subdivisions.csv` - Subdivision/region codes, names, and country associations
- `iso_codes_cities.csv` - City names with country and subdivision associations

## Output Structure

### JSON Structure
```json
{
  "countries": {
    "us": {
      "code": "us",
      "name": "United States"
    },
    "ca": {
      "code": "ca", 
      "name": "Canada"
    }
  },
  "subdivisions": {
    "us-CA": {
      "code": "CA",
      "name": "California",
      "country_code": "us"
    }
  },
  "cities": {
    "us-San Francisco": {
      "name": "San Francisco",
      "country_code": "us",
      "subdivision_code": "CA",
      "subdivision_name": "California"
    }
  }
}
```

### CSV Structure

**countries.csv:**
```csv
code,name
us,United States
ca,Canada
```

**subdivisions.csv:**
```csv
code,name,country_code
CA,California,us
ON,Ontario,ca
```

**cities.csv:**
```csv
name,country_code,subdivision_code,subdivision_name
San Francisco,us,CA,California
Toronto,ca,ON,Ontario
```

## Examples

### Extract ISO codes to JSON
```bash
./iso_codes -license YOUR_LICENSE_KEY
```

### Extract to CSV with custom output location
```bash
./iso_codes -license YOUR_LICENSE_KEY -format csv -output ./output/country_data
```

### Use existing database file
```bash
./iso_codes -use-existing ./GeoLite2-City.mmdb -format both -output extracted_codes
```

## How It Works

1. **Database Download**: Downloads the MaxMind GeoLite2-City database (tar.gz format)
2. **Extraction**: Extracts the .mmdb database file from the archive  
3. **IP Sampling**: Samples IP addresses from different ranges to discover geographic data
4. **Code Extraction**: Extracts unique ISO country codes, subdivision codes, and city names
5. **Output Generation**: Saves the extracted data in the requested format(s)

## Technical Details

- **Language**: Go 1.21+
- **Dependencies**: 
  - `github.com/oschwald/maxminddb-golang` - MaxMind database reader
- **Database Source**: MaxMind GeoLite2-City database
- **Thread Safety**: All database operations are thread-safe using read-write mutexes
- **Memory Usage**: Efficient streaming processing of database contents

## Limitations

- The extraction is based on IP sampling, so it may not capture every possible ISO code in the database
- City extraction focuses on major cities and may not be exhaustive
- Requires internet connection for database download (unless using existing file)
- MaxMind license key is required for downloading (free account available)

## License

This project is open source. The MaxMind GeoLite2 database is provided under the Creative Commons Attribution-ShareAlike 4.0 International License.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Support

For issues related to this tool, please open an issue on GitHub.
For MaxMind database questions, refer to [MaxMind's documentation](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data).