package queue

import "filterfork-mediacmd/internal/profile"

// Job is a unit of work handed to the asynchronous worker.
type Job struct {
	Request profile.Request
}

// Queue is a bounded FIFO of transcode jobs.
type Queue struct {
	ch chan Job
}

// New returns a queue with room for size pending jobs.
func New(size int) *Queue {
	if size < 1 {
		size = 1
	}
	return &Queue{ch: make(chan Job, size)}
}

// Push appends a job to the queue.
func (q *Queue) Push(job Job) {
	q.ch <- job
}

// Close signals that no more jobs will be pushed.
func (q *Queue) Close() {
	close(q.ch)
}

// Jobs exposes the receive side of the queue.
func (q *Queue) Jobs() <-chan Job {
	return q.ch
}
