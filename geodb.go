package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/oschwald/maxminddb-golang"
)

const (
	GeoLite2Permalink     = "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=LICENSE_KEY&suffix=tar.gz"
	GeoLite2TarGzFilename = "GeoLite2-City.tar.gz"
	GeoLite2Filename      = "GeoLite2-City.mmdb"
)

// GeoDB handles MaxMind GeoLite2 database operations
type GeoDB struct {
	licenseKey   string
	downloadPath string
	downloadURL  string
	db           *maxminddb.Reader
	m            sync.RWMutex
}

// NewGeoDB creates a new GeoDB instance
func NewGeoDB(licenseKey, downloadPath, downloadURL string) (*GeoDB, error) {
	if downloadURL == "" {
		downloadURL = GeoLite2Permalink
	}

	geoDB := &GeoDB{
		licenseKey:   licenseKey,
		downloadPath: downloadPath,
		downloadURL:  downloadURL,
	}

	if licenseKey == "" {
		return nil, fmt.Errorf("license key is required")
	}
	if downloadPath == "" {
		return nil, fmt.Errorf("download path is required")
	}

	return geoDB, nil
}

// Update downloads and loads the MaxMind database
func (db *GeoDB) Update() error {
	if err := db.download(); err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}

	if err := db.unpackAndLoad(); err != nil {
		return fmt.Errorf("failed to unpack and load: %w", err)
	}

	// Clean up downloaded tar.gz file
	if err := os.Remove(filepath.Join(db.downloadPath, GeoLite2TarGzFilename)); err != nil {
		return fmt.Errorf("failed to clean up: %w", err)
	}

	return nil
}

// LoadFromFile loads database from existing file
func (db *GeoDB) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	db.m.Lock()
	defer db.m.Unlock()
	
	reader, err := maxminddb.FromBytes(data)
	if err != nil {
		return fmt.Errorf("failed to create reader: %w", err)
	}

	db.db = reader
	return nil
}

// GetReader returns the underlying MaxMind reader (thread-safe)
func (db *GeoDB) GetReader() *maxminddb.Reader {
	db.m.RLock()
	defer db.m.RUnlock()
	return db.db
}

// Close closes the database connection
func (db *GeoDB) Close() error {
	db.m.Lock()
	defer db.m.Unlock()
	
	if db.db != nil {
		return db.db.Close()
	}
	return nil
}

func (db *GeoDB) download() error {
	if err := os.MkdirAll(db.downloadPath, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	url := strings.Replace(db.downloadURL, "LICENSE_KEY", db.licenseKey, 1)
	fmt.Printf("Downloading database from MaxMind...\n")
	
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("bad response from MaxMind: status=%d body=%s", resp.StatusCode, string(body))
	}

	tarGz, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if len(tarGz) == 0 {
		return fmt.Errorf("received empty response from MaxMind")
	}

	filePath := filepath.Join(db.downloadPath, GeoLite2TarGzFilename)
	if err := os.WriteFile(filePath, tarGz, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("Downloaded %d bytes to %s\n", len(tarGz), filePath)
	return nil
}

func (db *GeoDB) unpackAndLoad() error {
	fmt.Printf("Extracting database...\n")
	
	file, err := os.Open(filepath.Join(db.downloadPath, GeoLite2TarGzFilename))
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	gzipFile, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipFile.Close()

	r := tar.NewReader(gzipFile)
	var out bytes.Buffer
	dbFound := false

	for {
		header, err := r.Next()
		if err == io.EOF {
			break
		} else if err != nil {
			return fmt.Errorf("error reading tar: %w", err)
		}

		if filepath.Base(header.Name) == GeoLite2Filename {
			dbFound = true
			if _, err := io.Copy(&out, r); err != nil {
				return fmt.Errorf("failed to copy database content: %w", err)
			}
			break
		}
	}

	if !dbFound {
		return fmt.Errorf("database file not found in archive")
	}

	fmt.Printf("Extracted database file, size: %d bytes\n", out.Len())

	db.m.Lock()
	defer db.m.Unlock()
	
	reader, err := maxminddb.FromBytes(out.Bytes())
	if err != nil {
		return fmt.Errorf("failed to create MaxMind reader: %w", err)
	}

	db.db = reader
	fmt.Printf("Successfully loaded database - Type: %s\n", reader.Metadata.DatabaseType)
	return nil
}