// Command kekcarousel is a small envelope-encryption key service. It keeps
// wrapped DEKs in a metadata store and can rewrap them when KEKs rotate.
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"kekcarousel/internal/dekwrap"
	"kekcarousel/internal/kekring"
	"kekcarousel/internal/rewrap"
	"kekcarousel/internal/store"
)

// seedLength is the number of bytes derived for each KEK.
const seedLength = 32

// seedKey derives deterministic key material for a version from a seed string.
func seedKey(seed string) []byte {
	sum := sha256.Sum256([]byte("kekcarousel/kek/" + seed))
	return sum[:seedLength]
}

// buildRing constructs a ring with the given active and retired versions.
func buildRing(active int, retired []int, seed string) *kekring.Ring {
	ring := kekring.New()
	for _, v := range retired {
		ring.Add(v, kekring.StateRetired, seedKey(fmt.Sprintf("%s/v%d", seed, v)))
	}
	ring.Add(active, kekring.StateActive, seedKey(fmt.Sprintf("%s/v%d", seed, active)))
	return ring
}

func parseVersions(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var v int
		if _, err := fmt.Sscanf(part, "%d", &v); err != nil {
			return nil, fmt.Errorf("bad version %q", part)
		}
		out = append(out, v)
	}
	return out, nil
}

func main() {
	log.SetFlags(0)

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "wrap":
		err = runWrap(os.Args[2:])
	case "create":
		err = runCreate(os.Args[2:])
	case "unwrap":
		err = runUnwrap(os.Args[2:])
	case "rewrap":
		err = runRewrap(os.Args[2:])
	case "ring":
		err = runRing(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: kekcarousel <command> [flags]

commands:
  wrap     wrap a DEK under the active version
  create   wrap a DEK and store the record in the metadata file
  unwrap   unwrap a stored DEK
  rewrap   migrate a batch of records to the active version
  ring     print the versions in a ring`)
}

func commonFlags(fs *flag.FlagSet) (*string, *string) {
	seed := fs.String("seed", "local", "key seed")
	active := fs.String("active", "2", "active version on the command line ring")
	return seed, active
}

func runWrap(args []string) error {
	fs := flag.NewFlagSet("wrap", flag.ExitOnError)
	seed, active := commonFlags(fs)
	retired := fs.String("retired", "", "comma-separated retired versions")
	dekID := fs.String("id", "", "DEK id")
	dekHex := fs.String("dek", "", "DEK bytes, hex encoded")
	wrapVer := fs.Int("wrap-ver", dekwrap.ActiveVersion, "version to wrap under; 0 means the active version")
	_ = fs.Parse(args)

	if *dekID == "" {
		return fmt.Errorf("wrap: -id is required")
	}
	dek, err := hex.DecodeString(*dekHex)
	if err != nil {
		return fmt.Errorf("wrap: bad -dek: %w", err)
	}
	av, err := parseActive(*active)
	if err != nil {
		return err
	}
	rv, err := parseVersions(*retired)
	if err != nil {
		return err
	}
	ring := buildRing(av, rv, *seed)
	w := dekwrap.New(ring)

	blob, ver, err := w.Wrap(*dekID, dek, *wrapVer)
	if err != nil {
		return err
	}
	out := map[string]any{
		"id":     *dekID,
		"blob":   base64.StdEncoding.EncodeToString(blob),
		"kekVer": ver,
	}
	return printJSON(out)
}

func runCreate(args []string) error {
	fs := flag.NewFlagSet("create", flag.ExitOnError)
	seed, active := commonFlags(fs)
	retired := fs.String("retired", "", "comma-separated retired versions")
	dekID := fs.String("id", "", "DEK id")
	dekHex := fs.String("dek", "", "DEK bytes, hex encoded")
	wrapVer := fs.Int("wrap-ver", dekwrap.ActiveVersion, "version to wrap under; 0 means the active version")
	metaPath := fs.String("meta", "", "metadata file (created if absent)")
	_ = fs.Parse(args)

	if *dekID == "" {
		return fmt.Errorf("create: -id is required")
	}
	if *metaPath == "" {
		return fmt.Errorf("create: -meta is required")
	}
	dek, err := hex.DecodeString(*dekHex)
	if err != nil {
		return fmt.Errorf("create: bad -dek: %w", err)
	}
	av, err := parseActive(*active)
	if err != nil {
		return err
	}
	rv, err := parseVersions(*retired)
	if err != nil {
		return err
	}
	ring := buildRing(av, rv, *seed)
	w := dekwrap.New(ring)

	meta := store.NewMeta()
	if err := loadMeta(meta, *metaPath); err != nil {
		return err
	}

	blob, ver, err := w.Wrap(*dekID, dek, *wrapVer)
	if err != nil {
		return err
	}
	if err := meta.Create(store.Record{ID: *dekID, Blob: blob, KekVer: ver}); err != nil {
		return err
	}
	if err := saveMeta(meta, *metaPath); err != nil {
		return err
	}
	out := map[string]any{
		"id":     *dekID,
		"blob":   base64.StdEncoding.EncodeToString(blob),
		"kekVer": ver,
	}
	return printJSON(out)
}

func runUnwrap(args []string) error {
	fs := flag.NewFlagSet("unwrap", flag.ExitOnError)
	seed, active := commonFlags(fs)
	retired := fs.String("retired", "", "comma-separated retired versions")
	dekID := fs.String("id", "", "DEK id")
	blobB64 := fs.String("blob", "", "blob, base64 encoded")
	ver := fs.Int("ver", 0, "recorded KEK version")
	_ = fs.Parse(args)

	if *dekID == "" {
		return fmt.Errorf("unwrap: -id is required")
	}
	blob, err := base64.StdEncoding.DecodeString(*blobB64)
	if err != nil {
		return fmt.Errorf("unwrap: bad -blob: %w", err)
	}
	av, err := parseActive(*active)
	if err != nil {
		return err
	}
	rv, err := parseVersions(*retired)
	if err != nil {
		return err
	}
	ring := buildRing(av, rv, *seed)
	w := dekwrap.New(ring)

	dek, err := w.Unwrap(*dekID, blob, *ver)
	if err != nil {
		return err
	}
	out := map[string]any{
		"id":  *dekID,
		"dek": hex.EncodeToString(dek),
	}
	return printJSON(out)
}

func runRewrap(args []string) error {
	fs := flag.NewFlagSet("rewrap", flag.ExitOnError)
	seed, active := commonFlags(fs)
	retired := fs.String("retired", "", "comma-separated retired versions")
	dryRun := fs.Bool("dry-run", false, "count without writing")
	metaPath := fs.String("meta", "", "metadata file (created if absent)")
	_ = fs.Parse(args)

	av, err := parseActive(*active)
	if err != nil {
		return err
	}
	rv, err := parseVersions(*retired)
	if err != nil {
		return err
	}
	ring := buildRing(av, rv, *seed)
	w := dekwrap.New(ring)

	meta := store.NewMeta()
	if *metaPath != "" {
		if err := loadMeta(meta, *metaPath); err != nil {
			return err
		}
	}
	job := rewrap.New(meta, ring, w, log.Default())
	res, err := job.Run(*dryRun)
	if err != nil {
		return err
	}
	if *metaPath != "" && !*dryRun {
		if err := saveMeta(meta, *metaPath); err != nil {
			return err
		}
	}
	out := map[string]any{
		"scanned": res.Scanned,
		"changed": res.Changed,
		"dryRun":  res.DryRun,
	}
	return printJSON(out)
}

func runRing(args []string) error {
	fs := flag.NewFlagSet("ring", flag.ExitOnError)
	_, active := commonFlags(fs)
	retired := fs.String("retired", "", "comma-separated retired versions")
	_ = fs.Parse(args)

	av, err := parseActive(*active)
	if err != nil {
		return err
	}
	rv, err := parseVersions(*retired)
	if err != nil {
		return err
	}
	ring := buildRing(av, rv, "local")
	out := map[string]any{
		"active":   av,
		"retired":  rv,
		"versions": ring.Versions(),
	}
	return printJSON(out)
}

func parseActive(s string) (int, error) {
	var v int
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d", &v); err != nil {
		return 0, fmt.Errorf("bad -active %q", s)
	}
	return v, nil
}

// diskRecord is the on-disk shape of a store.Record.
type diskRecord struct {
	ID     string `json:"id"`
	Blob   string `json:"blob"`
	KekVer int    `json:"kekVer"`
}

func loadMeta(meta *store.Meta, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var recs []diskRecord
	if err := json.Unmarshal(data, &recs); err != nil {
		return err
	}
	for _, rec := range recs {
		blob, err := base64.StdEncoding.DecodeString(rec.Blob)
		if err != nil {
			return err
		}
		if err := meta.Create(store.Record{ID: rec.ID, Blob: blob, KekVer: rec.KekVer}); err != nil {
			return err
		}
	}
	return nil
}

func saveMeta(meta *store.Meta, path string) error {
	recs := meta.List()
	out := make([]diskRecord, 0, len(recs))
	for _, rec := range recs {
		out = append(out, diskRecord{
			ID:     rec.ID,
			Blob:   base64.StdEncoding.EncodeToString(rec.Blob),
			KekVer: rec.KekVer,
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
