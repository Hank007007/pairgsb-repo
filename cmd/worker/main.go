package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"

	"filterfork-mediacmd/internal/profile"
	"filterfork-mediacmd/internal/queue"
	"filterfork-mediacmd/internal/render"
)

type jobRunner func(ctx context.Context, args []string) error

func execFFmpeg(ctx context.Context, args []string) error {
	cmd := execCommandContext(ctx, args)
	return cmd.Run()
}

// processJob validates a queued request, resolves its destination and runs the
// transcode unless an identical result is already cached.
func processJob(ctx context.Context, job queue.Job, outRoot string, cache *render.Cache, run jobRunner) error {
	req := job.Request

	if err := profile.ValidatePreset(req.Preset); err != nil {
		return err
	}

	outPath, err := render.OutputPath(outRoot, req.SourceKey, req.Format)
	if err != nil {
		return err
	}

	key := render.DedupeKey(req)
	if cached, ok := cache.Get(key); ok {
		log.Printf("cache hit key=%q path=%q", key, cached)
		return nil
	}

	args := render.BuildArgv(req, outPath)
	if err := run(ctx, args); err != nil {
		return err
	}

	cache.Put(key, outPath)
	log.Printf("rendered key=%q path=%q", key, outPath)
	return nil
}

func main() {
	outRoot := flag.String("out", "output", "output root directory")
	source := flag.String("source", "", "source file key")
	preset := flag.String("preset", "standard", "transcode preset")
	format := flag.String("format", "mp4", "output format")
	resolution := flag.String("resolution", "1280x720", "output resolution, widthxheight")
	bitrate := flag.String("bitrate", "", "optional video bitrate")
	watermark := flag.String("watermark", "", "optional watermark text")
	flag.Parse()

	if *source == "" {
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	jobs := queue.New(4)
	jobs.Push(queue.Job{Request: profile.Request{
		SourceKey:  *source,
		Preset:     *preset,
		Format:     *format,
		Resolution: *resolution,
		Bitrate:    *bitrate,
		Watermark:  *watermark,
	}})
	jobs.Close()

	cache := render.NewCache()
	for job := range jobs.Jobs() {
		if err := processJob(ctx, job, *outRoot, cache, execFFmpeg); err != nil {
			log.Printf("job failed source=%q: %v", job.Request.SourceKey, err)
		}
	}
}
