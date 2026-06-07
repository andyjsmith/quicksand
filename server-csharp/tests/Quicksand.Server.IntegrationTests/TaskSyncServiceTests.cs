using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging.Abstractions;
using Moq;
using Quicksand.Server.BackgroundServices;
using Quicksand.Server.IntegrationTests.Infrastructure;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Models.Proxmox;

namespace Quicksand.Server.IntegrationTests;

/// <summary>
/// Integration tests for the TaskSyncService state machine.
/// These tests call SyncTasksAsync directly (not via HTTP) and verify
/// that deployment state transitions are applied correctly.
/// </summary>
public class TaskSyncServiceTests(QuicksandWebApplicationFactory factory) : IntegrationTestBase(factory)
{
	private static readonly Guid StubUserId = Guid.Parse("00000000-0000-0000-0000-000000000001");

	/// <summary>
	/// Creates a TaskSyncService instance using the test's service scope factory,
	/// the mock IProxmoxClient, and the mock IConfigManager.
	/// </summary>
	private TaskSyncService CreateSyncService()
	{
		var scopeFactory = Factory.Services.GetRequiredService<IServiceScopeFactory>();
		return new TaskSyncService(
			scopeFactory,
			Factory.MockProxmoxClient.Object,
			Factory.MockConfigManager.Object,
			NullLogger<TaskSyncService>.Instance);
	}

	/// <summary>
	/// Seeds a Deployment and a DeploymentTask directly into the DB.
	/// </summary>
	private async Task<(Deployment deployment, DeploymentTask task)> SeedDeploymentWithTaskAsync(
		DeploymentStatus deploymentStatus,
		TaskType taskType,
		TaskStage taskStage,
		string upid,
		Guid templateId)
	{
		var deployment = new Deployment
		{
			Id = Guid.NewGuid(),
			UserId = StubUserId,
			TemplateId = templateId,
			Name = "test-vm",
			Successful = false,
			Completed = false,
			Status = deploymentStatus,
			Network = "isolated",
			CreatedAt = DateTime.UtcNow,
		};

		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = taskType,
			Stage = taskStage,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		DbContext.Deployments.Add(deployment);
		DbContext.Tasks.Add(task);
		await DbContext.SaveChangesAsync();

		// Detach so subsequent queries return fresh data.
		DbContext.Entry(deployment).State = EntityState.Detached;
		DbContext.Entry(task).State = EntityState.Detached;

		return (deployment, task);
	}

	[Fact]
	public async Task SyncTasks_DeployCloneCompleted_AdvancesToStartStage()
	{
		// Arrange: seed a template, deployment (Deploying), and task (Deploy/Clone).
		Template template = await CreateTemplateAsync(name: "Sync Test Template");
		(Deployment deployment, _) = await SeedDeploymentWithTaskAsync(
			DeploymentStatus.Deploying,
			TaskType.Deploy,
			TaskStage.Clone,
			"clone-upid",
			template.Id);

		// Mock: clone task is completed+successful.
		Factory.MockProxmoxClient
			.Setup(p => p.GetTaskStatusAsync("clone-upid", It.IsAny<CancellationToken>()))
			.ReturnsAsync(new ProxmoxTaskStatus("clone-upid", IsCompleted: true, IsRunning: false, IsSuccessful: true, IsFailed: false));

		// Mock: StartVmAsync returns a new UPID.
		Factory.MockProxmoxClient
			.Setup(p => p.StartVmAsync(deployment.Id, It.IsAny<CancellationToken>()))
			.ReturnsAsync("start-upid");

		// Mock: UpdateVmConfigAsync completes successfully.
		Factory.MockProxmoxClient
			.Setup(p => p.UpdateVmConfigAsync(deployment.Id, It.IsAny<string>(), It.IsAny<string>(), It.IsAny<CancellationToken>()))
			.Returns(Task.CompletedTask);

		TaskSyncService syncService = CreateSyncService();

		// Act
		await syncService.SyncTasksAsync(CancellationToken.None);

		// Assert: task stage advanced to Start with new UPID.
		DeploymentTask updatedTask = await DbContext.Tasks.SingleAsync(t => t.DeploymentId == deployment.Id);
		Assert.Equal(TaskStage.Start, updatedTask.Stage);
		Assert.Equal("start-upid", updatedTask.Upid);

		// Assert: deployment status is Starting.
		Deployment updatedDeployment = await DbContext.Deployments.SingleAsync(d => d.Id == deployment.Id);
		Assert.Equal(DeploymentStatus.Starting, updatedDeployment.Status);
	}

	[Fact]
	public async Task SyncTasks_DeployStartCompleted_SetsRunning()
	{
		// Arrange: seed a template, deployment (Starting), and task (Deploy/Start).
		Template template = await CreateTemplateAsync(name: "Sync Test Template 2");
		(Deployment deployment, _) = await SeedDeploymentWithTaskAsync(
			DeploymentStatus.Starting,
			TaskType.Deploy,
			TaskStage.Start,
			"start-upid",
			template.Id);

		// Mock: start task is completed+successful.
		Factory.MockProxmoxClient
			.Setup(p => p.GetTaskStatusAsync("start-upid", It.IsAny<CancellationToken>()))
			.ReturnsAsync(new ProxmoxTaskStatus("start-upid", IsCompleted: true, IsRunning: false, IsSuccessful: true, IsFailed: false));

		TaskSyncService syncService = CreateSyncService();

		// Act
		await syncService.SyncTasksAsync(CancellationToken.None);

		// Assert: task record is deleted.
		bool taskExists = await DbContext.Tasks.AnyAsync(t => t.DeploymentId == deployment.Id);
		Assert.False(taskExists);

		// Assert: deployment is Running, Successful=true, Completed=true.
		Deployment updatedDeployment = await DbContext.Deployments.SingleAsync(d => d.Id == deployment.Id);
		Assert.Equal(DeploymentStatus.Running, updatedDeployment.Status);
		Assert.True(updatedDeployment.Successful);
		Assert.True(updatedDeployment.Completed);
	}

	[Fact]
	public async Task SyncTasks_StopCompleted_SetsStopped()
	{
		// Arrange: seed a template, deployment (Stopping), and task (Stop/None).
		Template template = await CreateTemplateAsync(name: "Sync Test Template 3");
		(Deployment deployment, _) = await SeedDeploymentWithTaskAsync(
			DeploymentStatus.Stopping,
			TaskType.Stop,
			TaskStage.None,
			"stop-upid",
			template.Id);

		// Mock: stop task is completed+successful.
		Factory.MockProxmoxClient
			.Setup(p => p.GetTaskStatusAsync("stop-upid", It.IsAny<CancellationToken>()))
			.ReturnsAsync(new ProxmoxTaskStatus("stop-upid", IsCompleted: true, IsRunning: false, IsSuccessful: true, IsFailed: false));

		TaskSyncService syncService = CreateSyncService();

		// Act
		await syncService.SyncTasksAsync(CancellationToken.None);

		// Assert: task record is deleted.
		bool taskExists = await DbContext.Tasks.AnyAsync(t => t.DeploymentId == deployment.Id);
		Assert.False(taskExists);

		// Assert: deployment status is Stopped.
		Deployment updatedDeployment = await DbContext.Deployments.SingleAsync(d => d.Id == deployment.Id);
		Assert.Equal(DeploymentStatus.Stopped, updatedDeployment.Status);
	}

	[Fact]
	public async Task SyncTasks_AnyTaskFailed_SetsDeploymentFailed()
	{
		// Arrange: seed a template, deployment (Deploying), and task (Deploy/Clone).
		Template template = await CreateTemplateAsync(name: "Sync Test Template 4");
		(Deployment deployment, _) = await SeedDeploymentWithTaskAsync(
			DeploymentStatus.Deploying,
			TaskType.Deploy,
			TaskStage.Clone,
			"fail-upid",
			template.Id);

		// Mock: task is completed but NOT successful (failed).
		Factory.MockProxmoxClient
			.Setup(p => p.GetTaskStatusAsync("fail-upid", It.IsAny<CancellationToken>()))
			.ReturnsAsync(new ProxmoxTaskStatus("fail-upid", IsCompleted: true, IsRunning: false, IsSuccessful: false, IsFailed: true));

		TaskSyncService syncService = CreateSyncService();

		// Act
		await syncService.SyncTasksAsync(CancellationToken.None);

		// Assert: task record is deleted.
		bool taskExists = await DbContext.Tasks.AnyAsync(t => t.DeploymentId == deployment.Id);
		Assert.False(taskExists);

		// Assert: deployment status is Failed.
		Deployment updatedDeployment = await DbContext.Deployments.SingleAsync(d => d.Id == deployment.Id);
		Assert.Equal(DeploymentStatus.Failed, updatedDeployment.Status);
	}
}
