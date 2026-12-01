// Command exposieve-demo replays the push batches under testdata/batches into
// an in-process registry and renders one scrape of /metrics to stdout.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"exposieve/internal/exposition"
	"exposieve/internal/httpapi"
	"exposieve/internal/registry"
)

func main() {
	dir := flag.String("dir", "testdata/batches", "directory holding batch JSON files")
	format := flag.String("format", "text", "scrape format: text or openmetrics")
	prune := flag.Duration("prune", 0, "retention window applied before the scrape; 0 disables pruning")
	flag.Parse()

	if *format != "text" && *format != "openmetrics" {
		fmt.Fprintf(os.Stderr, "unsupported format %q: want text or openmetrics\n", *format)
		os.Exit(2)
	}

	reg := registry.New(registry.NewQuota(registry.DefaultQuota))

	entries, err := os.ReadDir(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read batch dir: %v\n", err)
		os.Exit(1)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(*dir, name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", name, err)
			os.Exit(1)
		}
		var batch httpapi.IngestBatch
		if err := json.Unmarshal(data, &batch); err != nil {
			fmt.Fprintf(os.Stderr, "decode %s: %v\n", name, err)
			os.Exit(1)
		}
		for i := range batch.Samples {
			if batch.Samples[i].Timestamp == 0 {
				batch.Samples[i].Timestamp = reg.NowMillis()
			}
		}
		if _, err := reg.Add(batch.Tenant, batch.Samples); err != nil {
			fmt.Fprintf(os.Stderr, "ingest %s: %v\n", name, err)
			os.Exit(1)
		}
	}

	if *prune > 0 {
		removed := reg.Prune(*prune)
		fmt.Printf("pruned %d series\n", removed)
	}

	series := reg.Series()
	if *format == "openmetrics" {
		os.Stdout.Write(exposition.RenderOpenMetrics(series))
		return
	}
	os.Stdout.Write(exposition.RenderText(series))
}
