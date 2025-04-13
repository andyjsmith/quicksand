package tasks

import (
	"context"
	"log/slog"
	"strconv"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/go-co-op/gocron/v2"
)

type Manager struct {
	ProxClient *proxmox.Client
	DB         *db.Queries
	Scheduler  gocron.Scheduler
}

func NewManager(database *db.Queries, proxClient *proxmox.Client) *Manager {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}

	manager := &Manager{
		ProxClient: proxClient,
		DB:         database,
		Scheduler:  scheduler,
	}

	// Run sync job every 5 seconds
	// TODO: adjust longer or shorter
	j, err := scheduler.NewJob(gocron.CronJob("*/5 * * * * *", true), gocron.NewTask(syncTasks, manager), gocron.WithSingletonMode(gocron.LimitModeReschedule), gocron.WithName("SyncTasks"))
	if err != nil {
		panic(err)
	}

	slog.Info("Scheduled job: " + j.Name())

	return manager
}

func syncTasks(m *Manager) {
	// Get all allTasks from DB
	allTasks, err := m.DB.ListTasks(context.Background())
	if err != nil {
		slog.Error("Failed to get tasks from DB, " + err.Error())
		return
	}

	if len(allTasks) == 0 {
		return
	}

	// Loop over tasks and check their status in Proxmox
	slog.Info("Syncing " + strconv.Itoa(len(allTasks)) + " tasks")
	for _, task := range allTasks {
		taskType := TaskType(task.Type)

		taskStatus, err := m.ProxClient.TaskStatus(task.Upid)
		if err != nil {
			slog.Error("Failed to get task status from Proxmox, " + err.Error())
			continue
		}

		if !taskStatus.IsCompleted {
			// Don't care about tasks that are still in progress
			continue
		}

		switch taskType {
		case TaskTypeDeploy:
			err := m.UpdateDeploy(task, TaskStage(task.Stage), taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update deploy task, " + err.Error())
				// TODO: need to track number of errors and cancel/delete deployment if it reaches threshold
				continue
			}

		case TaskTypeDestroy:
			err := m.UpdateDestroy(task, TaskStage(task.Stage), taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update destroy task, " + err.Error())
				continue
			}

		case TaskTypeStop:
			err := m.UpdateStop(task, taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update stop task, " + err.Error())
				continue
			}

		case TaskTypeStart:
			err := m.UpdateStart(task, taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update start task, " + err.Error())
				continue
			}

		case TaskTypeRestart:
			err := m.UpdateRestart(task, taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update restart task, " + err.Error())
				continue
			}

		case TaskTypeSuspend:
			err := m.UpdateSuspend(task, taskStatus.IsSuccessful)
			if err != nil {
				slog.Error("Failed to update suspend task, " + err.Error())
				continue
			}

		case TaskTypeUnknown:
			slog.Warn("A task was set with unknown type, skipping")

		default:
			slog.Error("Unknown task type: " + string(task.Type))
		}
	}
}
