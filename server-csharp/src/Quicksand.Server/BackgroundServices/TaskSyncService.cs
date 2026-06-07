using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Configuration;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Models.Proxmox;
using Quicksand.Server.Services;

namespace Quicksand.Server.BackgroundServices;

/// <summary>
/// Background service that polls Proxmox every 5 seconds for pending task completion
/// and drives the deployment state machine. Replaces the gocron scheduler from the Go server.
/// </summary>
/// <remarks>
/// A new <see cref="IServiceScope"/> is created per tick so that the scoped
/// <see cref="QuicksandDbContext"/> is never held open across multiple cycles.
/// </remarks>
public class TaskSyncService(
    IServiceScopeFactory scopeFactory,
    IProxmoxClient proxmoxClient,
    IConfigManager configManager,
    ILogger<TaskSyncService> logger) : BackgroundService
{
    /// <summary>
    /// The Proxmox VM network interface used for the management/deployment network.
    /// Matches the Go server constant <c>NetworkInterface = "net9"</c>.
    /// </summary>
    private const string NetworkInterface = "net9";

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        using var timer = new PeriodicTimer(TimeSpan.FromSeconds(5));

        while (await timer.WaitForNextTickAsync(stoppingToken))
        {
            try
            {
                await SyncTasksAsync(stoppingToken);
            }
            catch (Exception ex)
            {
                // Log the error but continue to the next tick — the service must not crash.
                logger.LogError(ex, "Unhandled exception during task sync cycle");
            }
        }
    }

    /// <summary>
    /// Runs one sync cycle: loads all pending <see cref="DeploymentTask"/> records,
    /// checks their Proxmox status, and drives the deployment state machine.
    /// </summary>
    internal async Task SyncTasksAsync(CancellationToken ct)
    {
        using IServiceScope scope = scopeFactory.CreateScope();
        var db = scope.ServiceProvider.GetRequiredService<QuicksandDbContext>();

        var tasks = await db.Tasks
            .Include(t => t.Deployment)
            .ToListAsync(ct);

        if (tasks.Count == 0)
        {
            return;
        }

        logger.LogInformation("Syncing {Count} task(s)", tasks.Count);

        foreach (DeploymentTask task in tasks)
        {
            try
            {
                ProxmoxTaskStatus status = await proxmoxClient.GetTaskStatusAsync(task.Upid, ct);

                if (!status.IsCompleted)
                    continue;

                switch (task.Type)
                {
                    case TaskType.Deploy:
                        await HandleDeployAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Destroy:
                        await HandleDestroyAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Stop:
                        await HandleStopAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Start:
                        await HandleStartAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Restart:
                        await HandleRestartAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Suspend:
                        await HandleSuspendAsync(db, task, status.IsSuccessful, ct);
                        break;

                    case TaskType.Unknown:
                        logger.LogWarning("Task {TaskId} has unknown type, skipping", task.Id);
                        break;

                    default:
                        logger.LogError("Task {TaskId} has unrecognised type {Type}", task.Id, task.Type);
                        break;
                }
            }
            catch (Exception ex)
            {
                logger.LogError(ex, "Failed to process task {TaskId} (type={Type}, stage={Stage})",
                    task.Id, task.Type, task.Stage);
            }
        }
    }

    // -------------------------------------------------------------------------
    // State machine handlers
    // -------------------------------------------------------------------------

    /// <summary>
    /// Handles a completed <see cref="TaskType.Deploy"/> task.
    /// <list type="bullet">
    ///   <item><term>Clone stage success</term><description>
    ///     Configure the network bridge on the new VM, start it, advance the task to the
    ///     Start stage, and set the deployment status to <see cref="DeploymentStatus.Starting"/>.
    ///   </description></item>
    ///   <item><term>Start stage success</term><description>
    ///     Delete the task record and mark the deployment as
    ///     <see cref="DeploymentStatus.Running"/> with <c>Successful=true</c> and
    ///     <c>Completed=true</c>.
    ///   </description></item>
    ///   <item><term>Any failure</term><description>
    ///     Delete the task record and set the deployment status to
    ///     <see cref="DeploymentStatus.Failed"/>.
    ///   </description></item>
    /// </list>
    /// </summary>
    private async Task HandleDeployAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            switch (task.Stage)
            {
                case TaskStage.Clone:
                {
                    // Determine the bridge for the deployment's chosen network.
                    string bridge = ResolveNetworkBridge(task.Deployment.Network);

                    // Configure the VM's network interface if a bridge is required.
                    if (!string.IsNullOrEmpty(bridge))
                    {
                        await proxmoxClient.UpdateVmConfigAsync(
                            task.DeploymentId,
                            NetworkInterface,
                            $"e1000,bridge={bridge},firewall=1",
                            ct);
                    }

                    // Start the VM and capture the new UPID.
                    string startUpid = await proxmoxClient.StartVmAsync(task.DeploymentId, ct);

                    // Advance the task to the Start stage.
                    task.Upid = startUpid;
                    task.Stage = TaskStage.Start;
                    task.Progress = 50;

                    // Update the deployment status.
                    task.Deployment.Status = DeploymentStatus.Starting;

                    await db.SaveChangesAsync(ct);
                    break;
                }
                case TaskStage.Start:
                {
                    // VM is fully deployed and running.
                    Deployment deployment = task.Deployment;
                    deployment.Status = DeploymentStatus.Running;
                    deployment.Successful = true;
                    deployment.Completed = true;

                    db.Tasks.Remove(task);
                    await db.SaveChangesAsync(ct);
                    break;
                }
            }
        }
        else
        {
            logger.LogError("Deploy failed for VM {DeploymentId}", task.DeploymentId);

            task.Deployment.Status = DeploymentStatus.Failed;
            task.Deployment.Completed = true;
            task.Deployment.Successful = false;
            db.Tasks.Remove(task);
            await db.SaveChangesAsync(ct);
        }
    }

    /// <summary>
    /// Handles a completed <see cref="TaskType.Destroy"/> task.
    /// <list type="bullet">
    ///   <item><term>Stop stage success</term><description>
    ///     Call <see cref="IProxmoxClient.DeleteVmAsync"/> and advance the task to the
    ///     Destroy stage.
    ///   </description></item>
    ///   <item><term>Destroy stage success</term><description>
    ///     Remove the deployment record. The cascade FK (tasks → deployments) deletes the
    ///     task row as well, so the deployment disappears from the UI.
    ///   </description></item>
    ///   <item><term>Any failure</term><description>
    ///     Mark the deployment as <see cref="DeploymentStatus.Failed"/> and delete the task
    ///     so it is not left stuck showing "Deleting"; the user can then retry.
    ///   </description></item>
    /// </list>
    /// </summary>
    private async Task HandleDestroyAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            switch (task.Stage)
            {
                case TaskStage.Stop:
                {
                    // Stop completed — now delete the VM.
                    string deleteUpid = await proxmoxClient.DeleteVmAsync(task.DeploymentId, ct);

                    task.Upid = deleteUpid;
                    task.Stage = TaskStage.Destroy;

                    await db.SaveChangesAsync(ct);
                    break;
                }
                case TaskStage.Destroy:
                {
                    // VM has been fully destroyed — remove the deployment record.
                    // The cascade FK on tasks.deployment_id removes the task row too.
                    db.Deployments.Remove(task.Deployment);
                    await db.SaveChangesAsync(ct);
                    break;
                }
            }
        }
        else
        {
            logger.LogError("Destroy failed for VM {DeploymentId} at stage {Stage}",
                task.DeploymentId, task.Stage);

            // Leave the deployment in place (marked Failed) so the user can retry,
            // but clear the task so it isn't stuck showing "Deleting".
            task.Deployment.Status = DeploymentStatus.Failed;
            db.Tasks.Remove(task);
            await db.SaveChangesAsync(ct);
        }
    }

    /// <summary>
    /// Handles a completed <see cref="TaskType.Stop"/> task.
    /// On success, deletes the task and sets the deployment status to
    /// <see cref="DeploymentStatus.Stopped"/>. On failure, only deletes the task.
    /// </summary>
    private async Task HandleStopAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            task.Deployment.Status = DeploymentStatus.Stopped;
        }
        else
        {
            logger.LogError("Stop failed for VM {DeploymentId}", task.DeploymentId);
        }

        db.Tasks.Remove(task);
        await db.SaveChangesAsync(ct);
    }

    /// <summary>
    /// Handles a completed <see cref="TaskType.Start"/> task.
    /// On success, deletes the task and sets the deployment status to
    /// <see cref="DeploymentStatus.Running"/>. On failure, only deletes the task.
    /// </summary>
    private async Task HandleStartAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            task.Deployment.Status = DeploymentStatus.Running;
        }
        else
        {
            logger.LogError("Start failed for VM {DeploymentId}", task.DeploymentId);
        }

        db.Tasks.Remove(task);
        await db.SaveChangesAsync(ct);
    }

    /// <summary>
    /// Handles a completed <see cref="TaskType.Restart"/> task.
    /// On success, deletes the task and sets the deployment status to
    /// <see cref="DeploymentStatus.Running"/>. On failure, only deletes the task.
    /// </summary>
    private async Task HandleRestartAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            task.Deployment.Status = DeploymentStatus.Running;
        }
        else
        {
            logger.LogError("Restart failed for VM {DeploymentId}", task.DeploymentId);
        }

        db.Tasks.Remove(task);
        await db.SaveChangesAsync(ct);
    }

    /// <summary>
    /// Handles a completed <see cref="TaskType.Suspend"/> task.
    /// On success, deletes the task and sets the deployment status to
    /// <see cref="DeploymentStatus.Suspended"/>. On failure, only deletes the task.
    /// </summary>
    private async Task HandleSuspendAsync(
        QuicksandDbContext db,
        DeploymentTask task,
        bool successful,
        CancellationToken ct)
    {
        if (successful)
        {
            task.Deployment.Status = DeploymentStatus.Suspended;
        }
        else
        {
            logger.LogError("Suspend failed for VM {DeploymentId}", task.DeploymentId);
        }

        db.Tasks.Remove(task);
        await db.SaveChangesAsync(ct);
    }

    // -------------------------------------------------------------------------
    // Helpers
    // -------------------------------------------------------------------------

    /// <summary>
    /// Resolves the Proxmox bridge name for a given network identifier.
    /// Returns an empty string for the "isolated" network (no bridge required).
    /// </summary>
    private string ResolveNetworkBridge(string network)
    {
        QuicksandConfig config = configManager.Get();

        switch (network)
        {
            case "internet":
                return config.Networks.Internet.Bridge;
            case "isolated":
                return string.Empty;
            default:
            {
                // Custom network — look up by ID.
                CustomNetwork? customNetwork = configManager.GetCustomNetwork(network);
                return customNetwork?.Bridge ?? string.Empty;
            }
        }
    }
}