// Package rewrap migrates DEK records from an older KEK version to the active
// one. It reads records from the metadata store, re-wraps them, and writes them
// back.
package rewrap

import (
	"errors"
	"log"

	"kekcarousel/internal/dekwrap"
	"kekcarousel/internal/kekring"
	"kekcarousel/internal/store"
)

// Result reports what a job pass did.
type Result struct {
	// Scanned is the number of records selected for the pass.
	Scanned int
	// Changed is the number of records that were re-wrapped and written back.
	Changed int
	// DryRun reports whether the pass ran without mutating the store.
	DryRun bool
}

// Job rewraps DEK records under the active KEK version.
type Job struct {
	meta   *store.Meta
	wrap   *dekwrap.Wrapper
	ring   *kekring.Ring
	logger *log.Logger
}

// New builds a Job over the given store, ring, and wrapper.
func New(meta *store.Meta, ring *kekring.Ring, wrapper *dekwrap.Wrapper, logger *log.Logger) *Job {
	if logger == nil {
		logger = log.Default()
	}
	return &Job{meta: meta, wrap: wrapper, ring: ring, logger: logger}
}

// Run performs one pass. When dryRun is true no record is written.
func (j *Job) Run(dryRun bool) (Result, error) {
	active, ok := j.ring.Active()
	if !ok {
		return Result{}, errors.New("rewrap: ring has no active version")
	}

	pending := j.pending(active)
	res := Result{Scanned: len(pending), Changed: len(pending), DryRun: dryRun}
	if dryRun {
		return res, nil
	}

	changed := 0
	for _, rec := range pending {
		if _, err := j.ring.Resolve(rec.KekVer); err != nil {
			j.logger.Printf("rewrap: skip %s: %v", rec.ID, err)
			continue
		}

		dek, err := j.wrap.Unwrap(rec.ID, rec.Blob, rec.KekVer)
		if err != nil {
			j.logger.Printf("rewrap: skip %s: %v", rec.ID, err)
			continue
		}
		blob, _, err := j.wrap.Wrap(rec.ID, dek, dekwrap.ActiveVersion)
		if err != nil {
			j.logger.Printf("rewrap: skip %s: %v", rec.ID, err)
			continue
		}
		if err := j.meta.Update(rec.ID, blob); err != nil {
			return res, err
		}
		j.logger.Printf("rewrapped ok id=%s from v%d to v%d", rec.ID, rec.KekVer, active)
		changed++
	}
	res.Changed = changed
	return res, nil
}

// pending selects the records that still need re-wrapping.
func (j *Job) pending(active int) []store.Record {
	var out []store.Record
	for _, rec := range j.meta.List() {
		if rec.KekVer != active {
			out = append(out, rec)
		}
	}
	return out
}
