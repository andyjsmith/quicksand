using System.Net;
using System.Net.Http.Json;
using System.Text.Json;
using Microsoft.EntityFrameworkCore;
using Moq;
using Quicksand.Server.IntegrationTests.Infrastructure;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Models.Proxmox;

namespace Quicksand.Server.IntegrationTests;

/// <summary>
/// Integration tests for the deployment flow: listing templates, deploying a template,
/// and handling not-found cases.
/// </summary>
public class DeploymentFlowTests(QuicksandWebApplicationFactory factory) : IntegrationTestBase(factory)
{
	private static readonly JsonSerializerOptions JsonOptions = new()
	{
		PropertyNameCaseInsensitive = true,
	};

	[Fact]
	public async Task ListTemplates_ReturnsAllTemplates()
	{
		// Arrange: seed 2 templates.
		Template t1 = await CreateTemplateAsync(name: "Template A");
		Template t2 = await CreateTemplateAsync(name: "Template B");

		// Act
		HttpResponseMessage response = await Client.GetAsync("/api/v1/templates");

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		var templates = JsonSerializer.Deserialize<List<TemplateSummaryDto>>(body, JsonOptions);

		Assert.NotNull(templates);
		Assert.Equal(2, templates.Count);
		Assert.Contains(templates, t => t.Id == t1.Id);
		Assert.Contains(templates, t => t.Id == t2.Id);
	}

	[Fact]
	public async Task DeployTemplate_CreatesDeploymentAndTask_WithCorrectInitialState()
	{
		// Arrange: seed a template and configure the mock to return a specific UPID.
		Template template = await CreateTemplateAsync(name: "Deploy Me", vmid: 200);

		Factory.MockProxmoxClient
			.Setup(p => p.CloneVmAsync(200, It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync((999, "fake-upid"));

		var requestBody = new { network = "isolated", name = "test-vm" };

		// Act
		HttpResponseMessage response = await Client.PostAsJsonAsync($"/api/v1/templates/{template.Id}/deploy", requestBody);

		// Assert: response
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		var dto = JsonSerializer.Deserialize<DeploymentDto>(body, JsonOptions);

		Assert.NotNull(dto);
		Assert.Equal(DeploymentStatus.Deleting, dto.Status);
		Assert.False(dto.Successful);
		Assert.False(dto.Completed);

		// Assert: DB has exactly 1 Deployment with correct status.
		var deployments = await DbContext.Deployments.ToListAsync();
		Assert.Single(deployments);
		Assert.Equal(DeploymentStatus.Deploying, deployments[0].Status);

		// Assert: DB has exactly 1 DeploymentTask with correct type, stage, and UPID.
		var tasks = await DbContext.Tasks.ToListAsync();
		Assert.Single(tasks);
		Assert.Equal(TaskType.Deploy, tasks[0].Type);
		Assert.Equal(TaskStage.Clone, tasks[0].Stage);
		Assert.Equal("fake-upid", tasks[0].Upid);
	}

	[Fact]
	public async Task GetTemplate_NotFound_Returns404()
	{
		// Act: request a template that does not exist.
		var randomId = Guid.NewGuid();
		HttpResponseMessage response = await Client.GetAsync($"/api/v1/templates/{randomId}");

		// Assert
		Assert.Equal(HttpStatusCode.NotFound, response.StatusCode);
	}
}
