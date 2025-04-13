package tasks

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
)

const NetworkInterface = "net9"

func (m *Manager) UpdateDeploy(task db.Task, stage TaskStage, successful bool) error {
	if successful {
		// If finished, check what stage it just completed (clone, start)
		if stage == TaskStageClone {
			// Finished cloning the VM

			// Configure the network
			deployment, err := m.DB.GetDeployment(context.Background(), task.DeploymentID)
			if err != nil {
				return fmt.Errorf("failed to get deployment: %w", err)
			}

			bridge := ""
			if deployment.Network == "internet" {
				bridge = config.Get().Networks.Internet.Bridge
			} else if deployment.Network == "isolated" {
				// No bridge for isolated
			} else {
				network, err := config.GetCustomNetwork(deployment.Network)
				if err != nil {
					return fmt.Errorf("failed to get custom network: %w", err)
				}
				bridge = network.Bridge
			}

			// Configure the new VM
			if bridge != "" {
				err = m.ProxClient.UpdateVMConfig(int(task.Vmid), NetworkInterface, "e1000,bridge="+bridge+",firewall=1")
				if err != nil {
					return fmt.Errorf("could not configure the VM: %w", err)
				}
			}

			// Start the start task and update this DB task Upid
			startTask, err := m.ProxClient.StartVM(int(task.Vmid))
			if err != nil {
				return fmt.Errorf("failed to start VM: %w", err)
			}

			// Set new UPID in DB
			_, err = m.DB.UpdateTask(context.Background(), db.UpdateTaskParams{
				ID:       task.ID,
				Upid:     string(startTask.UPID),
				Stage:    string(TaskStageStart),
				Progress: 50,
			})

			if err != nil {
				return fmt.Errorf("failed to update task in DB: %w", err)
			}

			// Set deployment status
			_, err = m.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
				ID:         task.DeploymentID,
				Successful: false,
				Completed:  false,
				Status:     db.DeploymentStatusStarting,
			})

			if err != nil {
				return fmt.Errorf("failed to update deployment in DB: %w", err)
			}
		} else if stage == TaskStageStart {
			// Finished starting the VM

			// Start is successful, delete task from DB and update deployment status
			err := m.DB.DeleteTask(context.Background(), task.ID)
			if err != nil {
				return fmt.Errorf("failed to delete task from DB: %w", err)
			}

			// Set deployment status
			_, err = m.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
				ID:         task.DeploymentID,
				Successful: true,
				Completed:  true,
				Status:     db.DeploymentStatusRunning,
			})

			if err != nil {
				return fmt.Errorf("failed to update deployment in DB: %w", err)
			}
		}
	} else {
		// Task failed
		slog.Error("Deploy failed for VM " + strconv.Itoa(int(task.Vmid)))

		// Delete task from DB
		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
		// Set deployment status to failure
		_, err = m.DB.UpdateDeployment(context.Background(), db.UpdateDeploymentParams{
			ID:         task.DeploymentID,
			Successful: false,
			Completed:  true,
			Status:     db.DeploymentStatusFailed,
		})

		if err != nil {
			return fmt.Errorf("failed to update deployment in DB: %w", err)
		}
	}

	return nil
}

func (m *Manager) UpdateDestroy(task db.Task, stage TaskStage, successful bool) error {
	if successful {
		if stage == TaskStageStop {
			// Stop is successful
			// Start new delete task
			deleteTask, err := m.ProxClient.DeleteVM(int(task.Vmid))
			if err != nil {
				return fmt.Errorf("failed to delete VM: %w", err)
			}

			// Set new UPID in DB
			_, err = m.DB.UpdateTask(context.Background(), db.UpdateTaskParams{
				ID:    task.ID,
				Upid:  string(deleteTask.UPID),
				Stage: string(TaskStageDestroy),
			})

			if err != nil {
				return fmt.Errorf("failed to update task in DB: %w", err)
			}

		} else if stage == TaskStageDestroy {
			// Destroy is successful
			// Delete task from DB
			err := m.DB.DeleteTask(context.Background(), task.ID)
			if err != nil {
				return fmt.Errorf("failed to delete task from DB: %w", err)
			}
		}
	} else {
		// Destroy failed
		// Delete task from DB
		slog.Error("Destroy failed for VM " + strconv.Itoa(int(task.Vmid)))

		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
	}

	return nil
}

func (m *Manager) UpdateStop(task db.Task, successful bool) error {
	if successful {
		// Stop is successful
		// Delete task from DB
		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}

		// Set deployment status
		_, err = m.DB.UpdateDeploymentStatus(context.Background(), db.UpdateDeploymentStatusParams{
			ID:     task.DeploymentID,
			Status: db.DeploymentStatusStopped,
		})
		if err != nil {
			return fmt.Errorf("failed to update deployment status in DB: %w", err)
		}
	} else {
		// Stop failed
		// Delete task from DB
		slog.Error("Stop failed for VM " + strconv.Itoa(int(task.Vmid)))

		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
	}
	return nil
}

func (m *Manager) UpdateStart(task db.Task, successful bool) error {
	if successful {
		// Start is successful
		// Delete task from DB
		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}

		// Set deployment status
		_, err = m.DB.UpdateDeploymentStatus(context.Background(), db.UpdateDeploymentStatusParams{
			ID:     task.DeploymentID,
			Status: db.DeploymentStatusRunning,
		})
		if err != nil {
			return fmt.Errorf("failed to update deployment status in DB: %w", err)
		}
	} else {
		// Start failed
		// Delete task from DB
		slog.Error("Start failed for VM " + strconv.Itoa(int(task.Vmid)))

		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
	}
	return nil
}

func (m *Manager) UpdateRestart(task db.Task, successful bool) error {
	if successful {
		// Restart is successful
		// Delete task from DB
		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}

		// Set deployment status
		_, err = m.DB.UpdateDeploymentStatus(context.Background(), db.UpdateDeploymentStatusParams{
			ID:     task.DeploymentID,
			Status: db.DeploymentStatusRunning,
		})
		if err != nil {
			return fmt.Errorf("failed to update deployment status in DB: %w", err)
		}
	} else {
		// Restart failed
		// Delete task from DB
		slog.Error("Restart failed for VM " + strconv.Itoa(int(task.Vmid)))

		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
	}
	return nil
}

func (m *Manager) UpdateSuspend(task db.Task, successful bool) error {
	if successful {
		// Suspend is successful
		// Delete task from DB
		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}

		// Set deployment status
		_, err = m.DB.UpdateDeploymentStatus(context.Background(), db.UpdateDeploymentStatusParams{
			ID:     task.DeploymentID,
			Status: db.DeploymentStatusSuspended,
		})
		if err != nil {
			return fmt.Errorf("failed to update deployment status in DB: %w", err)
		}
	} else {
		// Suspend failed
		// Delete task from DB
		slog.Error("Suspend failed for VM " + strconv.Itoa(int(task.Vmid)))

		err := m.DB.DeleteTask(context.Background(), task.ID)
		if err != nil {
			return fmt.Errorf("failed to delete task from DB: %w", err)
		}
	}
	return nil
}
