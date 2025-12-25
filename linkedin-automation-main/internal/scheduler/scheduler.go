// Package scheduler handles task scheduling and execution timing
package scheduler

import (
	"fmt"
	"time"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"go.uber.org/zap"
)

// Task represents a scheduled task
type Task struct {
	Name     string
	Function func() error
	Schedule Schedule
}

// Schedule defines when a task should run
type Schedule struct {
	// Cron expression or specific times
	CronExpression string
	// Business hours only
	BusinessHoursOnly bool
	// Days of week (0=Sunday, 1=Monday, ..., 6=Saturday)
	DaysOfWeek []int
	// Specific times of day
	TimesOfDay []string
}

// Scheduler manages task scheduling
type Scheduler struct {
	tasks  []*Task
	config *config.Config
	logger *zap.Logger
	stop   chan bool
}

// NewScheduler creates a new scheduler
func NewScheduler(cfg *config.Config) *Scheduler {
	return &Scheduler{
		tasks:  make([]*Task, 0),
		config: cfg,
		logger: logger.GetLogger(),
		stop:   make(chan bool),
	}
}

// AddTask adds a task to the scheduler
func (s *Scheduler) AddTask(task *Task) {
	s.tasks = append(s.tasks, task)
	s.logger.Info("Task added to scheduler", zap.String("task_name", task.Name))
}

// Start begins the scheduler
func (s *Scheduler) Start() {
	s.logger.Info("Starting scheduler")

	go func() {
		for {
			select {
			case <-s.stop:
				s.logger.Info("Scheduler stopped")
				return
			default:
				s.runTasks()
				time.Sleep(time.Minute) // Check every minute
			}
		}
	}()
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	s.logger.Info("Stopping scheduler")
	close(s.stop)
}

// runTasks executes tasks that are due
func (s *Scheduler) runTasks() {
	now := time.Now()

	for _, task := range s.tasks {
		if s.isTaskDue(task, now) {
			s.logger.Info("Executing scheduled task", zap.String("task_name", task.Name))
			
			go func(t *Task) {
				if err := t.Function(); err != nil {
					s.logger.Error("Scheduled task failed", 
						zap.String("task_name", t.Name),
						zap.Error(err))
				} else {
					s.logger.Info("Scheduled task completed successfully", zap.String("task_name", t.Name))
				}
			}(task)
		}
	}
}

// isTaskDue checks if a task should run now
func (s *Scheduler) isTaskDue(task *Task, now time.Time) bool {
	// Check business hours if required
	if task.Schedule.BusinessHoursOnly {
		if !s.isBusinessHours(now) {
			return false
		}
	}

	// Check days of week
	if len(task.Schedule.DaysOfWeek) > 0 {
		dayOfWeek := int(now.Weekday())
		found := false
		for _, day := range task.Schedule.DaysOfWeek {
			if day == dayOfWeek {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check times of day
	if len(task.Schedule.TimesOfDay) > 0 {
		hour := now.Hour()
		minute := now.Minute()
		timeStr := fmt.Sprintf("%02d:%02d", hour, minute)
		
		found := false
		for _, timeOfDay := range task.Schedule.TimesOfDay {
			if timeOfDay == timeStr {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// isBusinessHours checks if the current time is within business hours (9AM-5PM)
func (s *Scheduler) isBusinessHours(now time.Time) bool {
	hour := now.Hour()
	
	// Monday to Friday, 9AM to 5PM
	if int(now.Weekday()) >= 1 && int(now.Weekday()) <= 5 {
		if hour >= 9 && hour < 17 {
			return true
		}
	}
	
	return false
}

// AddBusinessHourTask adds a task that runs during business hours
func (s *Scheduler) AddBusinessHourTask(name string, function func() error) {
	task := &Task{
		Name:     name,
		Function: function,
		Schedule: Schedule{
			BusinessHoursOnly: true,
			DaysOfWeek:        []int{1, 2, 3, 4, 5}, // Monday to Friday
		},
	}
	
	s.AddTask(task)
}

// AddDailyTask adds a task that runs once per day at a specific time
func (s *Scheduler) AddDailyTask(name string, function func() error, timeOfDay string) {
	task := &Task{
		Name:     name,
		Function: function,
		Schedule: Schedule{
			DaysOfWeek: []int{0, 1, 2, 3, 4, 5, 6}, // Every day
			TimesOfDay: []string{timeOfDay},
		},
	}
	
	s.AddTask(task)
}

// AddWeeklyTask adds a task that runs once per week
func (s *Scheduler) AddWeeklyTask(name string, function func() error, dayOfWeek int, timeOfDay string) {
	task := &Task{
		Name:     name,
		Function: function,
		Schedule: Schedule{
			DaysOfWeek: []int{dayOfWeek},
			TimesOfDay: []string{timeOfDay},
		},
	}
	
	s.AddTask(task)
}