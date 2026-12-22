package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/reugn/go-quartz/quartz"
)

type slowJob struct {
	started  chan struct{}
	finished atomic.Bool
}

func (j *slowJob) Description() string { return "slow job of the stop test" }

func (j *slowJob) Execute(context.Context) error {
	select {
	case j.started <- struct{}{}:
	default:
		return nil
	}
	time.Sleep(300 * time.Millisecond)
	j.finished.Store(true)
	return nil
}

func TestStopScheduler_WaitsForTheRunningJob(t *testing.T) {
	job := &slowJob{started: make(chan struct{}, 1)}
	scheduleJob(job, "* * * * * *", "stop_test")
	t.Cleanup(func() { _ = sched.DeleteJob(quartz.NewJobKey(job.Description())) })
	select {
	case <-job.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the job never ran")
	}
	if !stopScheduler(5 * time.Second) {
		t.Fatal("stopScheduler gave up on a job that takes 300ms")
	}
	if !job.finished.Load() {
		t.Error("stopScheduler returned before the running job finished")
	}
}
