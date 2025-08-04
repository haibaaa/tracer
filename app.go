package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tracer/ent"
	"tracer/ent/tasks"
)

var embeddedDb embed.FS

type App struct {
	Client *ent.Client
	ctx    context.Context
}

type PureTask struct {
	CurStreak  int
	MaxStreak  int
	IsComplete bool
}

func NewApp(client *ent.Client) *App {
	app := &App{
		Client: client,
	}
	return app
}

// Called at app startup
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.resetIfStreakBroken()
}

// Set up db
func setupDatabase() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		panic("could not find config dir: " + err.Error())
	}

	dbPath := filepath.Join(configDir, "tracer.db")

	// Generate only if not there already
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		data, err := embeddedDb.ReadFile("embed/default.db")
		if err != nil {
			panic("could not read embedded db: " + err.Error())
		}
		if err := os.WriteFile(dbPath, data, 0644); err != nil {
			panic("could not write db to config dir: " + err.Error())
		}
		fmt.Println("copied default.db to: ", dbPath)
	} else {
		fmt.Println("existing db found at: ", dbPath)
	}
}

// Check all tasks and reset streaks if last submission was > 48h ago
func (a *App) resetIfStreakBroken() {
	tasks := a.Client.Tasks.Query().AllX(a.ctx)
	for _, task := range tasks {
		lastDay := task.LastSubmit.Truncate(24 * time.Hour)
		if time.Since(lastDay) > 48*time.Hour {
			a.resetStreak(task.ID)
		}
	}
}

// Reset a specific task's current streak to 0
func (a *App) resetStreak(id int) {
	_, err := a.Client.Tasks.UpdateOneID(id).
		SetCurStreak(0).
		Save(a.ctx)
	if err != nil {
		println("db update err")
	}
}

// Called when a task is marked as completed
func (a *App) MarkComplete(taskName string) {
	task := a.fetchTask(taskName)
	a.updateStreak(&task)
	a.updateLastSubmit(&task)
}

func (a *App) FetchPureTask(taskName string) PureTask {
	var pureTask PureTask
	task := a.fetchTask(taskName)
	pureTask.CurStreak = task.CurStreak
	pureTask.MaxStreak = task.MaxStreak

	now := time.Now()
	last := task.LastSubmit

	// Truncate both to date (remove time-of-day part) and compare
	if last.Truncate(24 * time.Hour).Before(now.Truncate(24 * time.Hour)) {
		pureTask.IsComplete = true
	} else {
		pureTask.IsComplete = false
	}

	return pureTask
}

// fetch a task by name
func (a *App) fetchTask(taskName string) ent.Tasks {
	return *a.Client.Tasks.Query().
		Where(tasks.TaskName(taskName)).
		OnlyX(a.ctx)
}

// Update streak after a successful task completion
func (a *App) updateStreak(task *ent.Tasks) {
	_, err := a.Client.Tasks.UpdateOneID(task.ID).
		SetCurStreak(task.CurStreak + 1).
		SetMaxStreak(max(task.CurStreak+1, task.MaxStreak)).
		Save(a.ctx)
	if err != nil {
		println("db update err")
	}
}

// Update the lastSubmit time to now
func (a *App) updateLastSubmit(task *ent.Tasks) {
	_, err := a.Client.Tasks.UpdateOneID(task.ID).
		SetLastSubmit(time.Now()).
		Save(a.ctx)
	if err != nil {
		println("db update err")
	}
}
