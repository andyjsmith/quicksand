package scheduler

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/go-co-op/gocron/v2"
)

func New(c *config.AppConfig) gocron.Scheduler {
	s, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}

	// Run sync job every 5 seconds
	// TODO: adjust longer or shorter
	j, err := s.NewJob(gocron.CronJob("*/5 * * * * *", true), gocron.NewTask(syncTasks, c), gocron.WithSingletonMode(gocron.LimitModeReschedule), gocron.WithName("SyncTasks"))
	if err != nil {
		panic(err)
	}

	slog.Info("Scheduled job: " + j.Name())

	return s
}

func syncTasks(c *config.AppConfig) {
	// Get all tasks from DB
	tasks, err := c.DB.ListTasks(context.Background())
	if err != nil {
		slog.Error("Failed to get tasks from DB, " + err.Error())
		return
	}

	if len(tasks) == 0 {
		return
	}

	// Loop over tasks and check their status in Proxmox
	slog.Info("Syncing " + strconv.Itoa(len(tasks)) + " tasks")
	for _, task := range tasks {
		taskStatus, err := c.ProxClient.TaskStatus(task.Upid)
		if err != nil {
			slog.Error("Failed to get task status from Proxmox, " + err.Error())
			continue
		}

		parsedUpid, err := proxmox.ParseUpid(task.Upid)
		if err != nil {
			slog.Error("Failed to parse task upid, " + err.Error())
			continue
		}

		switch task.Type {
		case db.TaskTypeDeploy:
			if taskStatus.IsCompleted && taskStatus.IsSuccessful {
				// If finished, check what stage it is at (clone, start)
				if parsedUpid.Type == proxmox.TaskTypeClone {
					// Start the start task and update this DB task Upid
					startTask, err := c.ProxClient.StartVM(int(task.Vmid))
					if err != nil {
						slog.Error("Failed to start VM, " + err.Error())
						continue
					}

					// Set new UPID in DB
					_, err = c.DB.UpdateTask(context.Background(), db.UpdateTaskParams{
						ID:   task.ID,
						Upid: string(startTask.UPID),
					})

					if err != nil {
						slog.Error("Failed to update task in DB, " + err.Error())
						continue
					}

					// Set deployment status
					_, err = c.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
						ID:         task.DeploymentID,
						Successful: false,
						Completed:  false,
						Status:     db.DeploymentStatusStarting,
					})

					if err != nil {
						slog.Error("Failed to update deployment in DB, " + err.Error())
						continue
					}
				} else if parsedUpid.Type == proxmox.TaskTypeStart {
					// Start is successful, delete task from DB and update deployment status
					err = c.DB.DeleteTask(context.Background(), task.ID)
					if err != nil {
						slog.Error("Failed to delete task from DB, " + err.Error())
						continue
					}

					// Set deployment status
					_, err = c.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
						ID:         task.DeploymentID,
						Successful: true,
						Completed:  true,
						Status:     db.DeploymentStatusRunning,
					})

					if err != nil {
						slog.Error("Failed to update deployment in DB, " + err.Error())
						continue
					}
				}
			} else if taskStatus.IsCompleted && !taskStatus.IsSuccessful {
				// Task failed
				slog.Error("Deploy failed for VM " + strconv.Itoa(int(task.Vmid)))

				// Delete task from DB
				err = c.DB.DeleteTask(context.Background(), task.ID)
				if err != nil {
					slog.Error("Failed to delete task from DB, " + err.Error())
					continue
				}
				// Set deployment status to failure
				_, err = c.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
					ID:         task.DeploymentID,
					Successful: false,
					Completed:  true,
					Status:     db.DeploymentStatusFailed,
				})

				if err != nil {
					slog.Error("Failed to update deployment in DB, " + err.Error())
					continue
				}
			}

			// If not finished, do nothing

		case db.TaskTypeDestroy:
			if taskStatus.IsCompleted && taskStatus.IsSuccessful {
				if parsedUpid.Type == proxmox.TaskTypeStop {
					// Stop is successful
					// Start new delete task
					deleteTask, err := c.ProxClient.DeleteVM(int(task.Vmid))
					if err != nil {
						slog.Error("Failed to delete VM, " + err.Error())
						continue
					}

					// Set new UPID in DB
					_, err = c.DB.UpdateTask(context.Background(), db.UpdateTaskParams{
						ID:   task.ID,
						Upid: string(deleteTask.UPID),
					})

					if err != nil {
						slog.Error("Failed to update task in DB, " + err.Error())
						continue
					}

				} else if parsedUpid.Type == proxmox.TaskTypeDestroy {
					// Destroy is successful
					// Delete task from DB
					err = c.DB.DeleteTask(context.Background(), task.ID)
					if err != nil {
						slog.Error("Failed to delete task from DB, " + err.Error())
						continue
					}
				}
			} else if taskStatus.IsCompleted && !taskStatus.IsSuccessful {
				// Destroy failed
				// Delete task from DB
				slog.Error("Destroy failed for VM " + strconv.Itoa(int(task.Vmid)))

				err = c.DB.DeleteTask(context.Background(), task.ID)
				if err != nil {
					slog.Error("Failed to delete task from DB, " + err.Error())
					continue
				}
			}
		case db.TaskTypeUnknown:
			slog.Warn("A task was set with unknown type, skipping")
		default:
			slog.Error("Unknown task type: " + string(task.Type))
		}
	}
}
