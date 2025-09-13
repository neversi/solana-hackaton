package cron

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Cron keeps track of entries and runs the registered jobs on the schedule
type Cron struct {
	entries     []*Entry
	stop        chan struct{}
	reset       chan context.Context
	snapshot    chan chan []*Entry
	newEntry    chan *Entry
	removeEntry chan uuid.UUID
	now         chan *Entry
	running     bool
	errFunc     func(any)
}

// Job is an interface for registering jobs
type Job interface {
	Run(ctx context.Context) error
}

// Entry is a wrapper for a job. It as methods for control state of the job
type Entry struct {
	id       uuid.UUID
	schedule time.Duration
	job      Job
	running  bool
	ctx      context.Context
	cancel   context.CancelFunc
	ticker   *time.Ticker
	cron     *Cron
}

// FuncJob is a wrapper that turns func() into Job
type FuncJob func(ctx context.Context) error

func (f FuncJob) Run(ctx context.Context) error { return f(ctx) }

// New returns a new Cron job runner. errFunc is used for handling recovered panics and errors.
func New(errFunc func(any)) *Cron {
	return &Cron{
		entries:     make([]*Entry, 0, 200),
		stop:        make(chan struct{}),
		reset:       make(chan context.Context),
		snapshot:    make(chan chan []*Entry),
		newEntry:    make(chan *Entry),
		removeEntry: make(chan uuid.UUID),
		now:         make(chan *Entry),
		running:     false,
		errFunc:     errFunc,
	}
}

// Start the cron scheduler in its own go-routine, or no-op if already started.
func (c *Cron) Start(ctx context.Context) {
	if c.running {
		return
	}
	c.running = true
	go c.run(ctx)
}

// Run the cron scheduler, or no-op if already running.
func (c *Cron) Run(ctx context.Context) {
	if c.running {
		return
	}
	c.running = true
	c.run(ctx)
}

// Stop if Cron is running
func (c *Cron) Stop() {
	if c.running {
		c.stop <- struct{}{}
	}
}

// Returns a snapshot of entries in real time
func (c *Cron) Entries() []*Entry {
	if c.running {
		replyCh := make(chan []*Entry)
		c.snapshot <- replyCh
		return <-replyCh
	}
	return c.entries
}

// Stop stops the cron entry and removes from entries list if running
func (e *Entry) Stop() {
	if !e.running {
		return
	}
	e.ticker.Stop()
	e.cancel()
	e.cron.removeEntry <- e.id
}

// SetSchedule sets the scheule of the cron job entry
func (e *Entry) SetSchedule(newSchedule time.Duration) {
	if e.running {
		e.ticker.Reset(newSchedule)
	}
	e.schedule = newSchedule
}

// Get entry schedule
func (e *Entry) GetSchedule() time.Duration {
	return e.schedule
}

// Get entry id
func (e *Entry) GetId() uuid.UUID {
	return e.id
}

// Reset removes all scheduled jobs and restarts Cron, or no-op if Cron is not started. ctx is used when calling Cron.Start() to restart Cron
func (c *Cron) Reset(ctx context.Context) {
	c.reset <- ctx
}

func (c *Cron) run(ctx context.Context) {
	ctx, cancelTickers := context.WithCancel(ctx)
	for _, entry := range c.entries {
		c.startTicker(ctx, entry)
	}

	for {
		select {
		case <-ctx.Done():
			cancelTickers()
			c.running = false
			return
		case <-c.stop:
			cancelTickers()
			c.running = false
			return
		case ctx := <-c.reset:
			cancelTickers()
			c.running = false
			c.entries = nil
			c.Start(ctx)
			return
		case replyCh := <-c.snapshot:
			entriesCopy := make([]*Entry, len(c.entries))
			copy(entriesCopy, c.entries)
			replyCh <- entriesCopy
		case entry := <-c.newEntry:
			c.entries = append(c.entries, entry)
			c.startTicker(ctx, entry)
		case id := <-c.removeEntry:
			c.removeCronEntry(id)
		case entry := <-c.now:
			go c.runWithRecovery(entry)
		}
	}
}

func (c *Cron) runWithRecovery(entry *Entry) {
	defer func() {
		if err := recover(); err != nil {
			c.errFunc(err)
			return
		}
	}()
	err := entry.job.Run(entry.ctx)
	if err != nil {
		c.errFunc(err)
		return
	}
}

func (c *Cron) startTicker(ctx context.Context, entry *Entry) {
	entry.cron = c

	ctx, cancel := context.WithCancel(ctx)
	entry.ctx = ctx
	entry.cancel = cancel

	ticker := time.NewTicker(entry.schedule)
	entry.ticker = ticker

	entry.running = true

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.now <- entry
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (c *Cron) removeCronEntry(id uuid.UUID) {
	for i, entry := range c.entries {
		if entry.id == id {
			lastI := len(c.entries) - 1
			c.entries[i] = c.entries[lastI]
			c.entries = c.entries[:lastI]
			break
		}
	}
}

// AddJob adds a Job to the Cron to be run on the given schedule.
func (c *Cron) AddJob(schedule time.Duration, cmd Job) *Entry {
	entry := Entry{
		id:       uuid.New(),
		schedule: schedule,
		job:      cmd,
	}
	if c.running {
		c.newEntry <- &entry
		return &entry
	}
	c.entries = append(c.entries, &entry)
	return &entry
}

// AddFunc adds a func to the Cron to be run on the given schedule.
func (c *Cron) AddJobFunc(schedule time.Duration, cmd func(ctx context.Context) error) *Entry {
	return c.AddJob(schedule, FuncJob(cmd))
}
