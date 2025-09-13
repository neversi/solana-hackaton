/*
Package cron provides a lightweight scheduler to run jobs at fixed intervals.

Usage

Jobs can be registered using the Job interface or by passing a simple func via AddJobFunc. 
The scheduler runs all jobs in separate goroutines at the specified intervals. 
New jobs can be added dynamically while the scheduler is running.

Example:

	c := cron.New(func(err any) {
		log.Printf("Job error: %v", err)
	})

	c.AddJobFunc(10*time.Second, func() error {
		fmt.Println("This runs every 10 seconds")
		return nil
	})

	c.Start()

	...
	// Add more jobs even after the scheduler has started
	c.AddJobFunc(1*time.Minute, func() error {
		fmt.Println("This runs every 1 minute")
		return nil
	})

	...
	c.Stop()  // Gracefully stops the scheduler

Job Interface

To register custom jobs, implement the Job interface:

	type Job interface {
		Run() error
	}

Alternatively, use AddJobFunc to register a plain function:

	c.AddJobFunc(5*time.Second, func() error {
		// logic here
		return nil
	})

Interval Scheduling

Each job is scheduled to run at a fixed interval. 
The interval begins once the job is registered or when the scheduler starts.

Note:
- Job intervals are independent; each job has its own ticker.
- Jobs run concurrently

Dynamic Job Registration

The scheduler supports live job registration. If the scheduler is already 
running, jobs added via `AddJob` or `AddJobFunc` will start immediately.

Error Handling

Provide a callback to New to capture and handle panics or returned errors:

	c := cron.New(func(err any) {
		fmt.Printf("Job failed or panicked: %v\n", err)
	})

Thread Safety

This package is safe for dynamic job additions during runtime once Cron is started.
*/
package cron
