using System.Net;
using System.Text.Json;
using Quicksand.Server.IntegrationTests.Infrastructure;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.IntegrationTests;

/// <summary>
/// Integration tests verifying that sensitive credential fields (Vmid, Iface, Username, Password)
/// are never exposed via the public template endpoints, and are always present in admin endpoints.
/// </summary>
public class CredentialExposureTests(QuicksandWebApplicationFactory factory) : IntegrationTestBase(factory)
{
	private static readonly JsonSerializerOptions JsonOptions = new()
	{
		PropertyNameCaseInsensitive = true,
	};

	[Fact]
	public async Task PublicTemplateList_NeverExposesCredentials()
	{
		// Arrange: seed a template with sensitive fields.
		await CreateTemplateAsync(
			name: "Public Template",
			vmid: 100,
			iface: "eth0",
			username: "admin",
			password: "secret");

		// Act
		HttpResponseMessage response = await Client.GetAsync("/api/v1/templates");

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		JsonDocument doc = JsonDocument.Parse(body);

		AssertNoCredentialsInJsonArray(doc.RootElement, body);
	}

	[Fact]
	public async Task PublicTemplateGet_NeverExposesCredentials()
	{
		// Arrange: seed a template with sensitive fields.
		Template template = await CreateTemplateAsync(
			name: "Public Single Template",
			vmid: 100,
			iface: "eth0",
			username: "admin",
			password: "secret");

		// Act
		HttpResponseMessage response = await Client.GetAsync($"/api/v1/templates/{template.Id}");

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		JsonDocument doc = JsonDocument.Parse(body);

		AssertNoCredentialsInJsonObject(doc.RootElement, body);
	}

	[Fact]
	public async Task AdminTemplateList_IncludesAllFields()
	{
		// Arrange: seed a template with known credential values.
		Template template = await CreateTemplateAsync(
			name: "Admin Template",
			vmid: 42,
			iface: "eth0",
			username: "admin",
			password: "secret");

		// Act
		HttpResponseMessage response = await Client.GetAsync("/api/v1/admin/templates");

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		var templates = JsonSerializer.Deserialize<List<TemplateAdminDto>>(body, JsonOptions);

		Assert.NotNull(templates);
		TemplateAdminDto dto = Assert.Single(templates);

		Assert.Equal(template.Id, dto.Id);
		Assert.Equal(42, dto.Vmid);
		Assert.Equal("eth0", dto.Iface);
		Assert.Equal("admin", dto.Username);
		Assert.Equal("secret", dto.Password);
	}

	[Fact]
	public async Task AdminTemplateGet_IncludesAllFields()
	{
		// Arrange: seed a template with known credential values.
		Template template = await CreateTemplateAsync(
			name: "Admin Single Template",
			vmid: 99,
			iface: "eth1",
			username: "root",
			password: "p@ssw0rd");

		// Act
		HttpResponseMessage response = await Client.GetAsync($"/api/v1/admin/templates/{template.Id}");

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		var dto = JsonSerializer.Deserialize<TemplateAdminDto>(body, JsonOptions);

		Assert.NotNull(dto);
		Assert.Equal(template.Id, dto.Id);
		Assert.Equal(99, dto.Vmid);
		Assert.Equal("eth1", dto.Iface);
		Assert.Equal("root", dto.Username);
		Assert.Equal("p@ssw0rd", dto.Password);
	}

	// -------------------------------------------------------------------------
	// Helpers
	// -------------------------------------------------------------------------

	/// <summary>
	/// Asserts that a JSON array element does not contain credential values or property names.
	/// </summary>
	private static void AssertNoCredentialsInJsonArray(JsonElement root, string rawJson)
	{
		Assert.Equal(JsonValueKind.Array, root.ValueKind);
		foreach (JsonElement element in root.EnumerateArray())
		{
			AssertNoCredentialsInJsonObject(element, rawJson);
		}
	}

	/// <summary>
	/// Asserts that a JSON object does not contain credential values or property names.
	/// </summary>
	private static void AssertNoCredentialsInJsonObject(JsonElement element, string rawJson)
	{
		Assert.Equal(JsonValueKind.Object, element.ValueKind);

		// Check that sensitive property names are not present (case-insensitive).
		var sensitivePropertyNames = new[] { "vmid", "iface", "username", "password" };
		foreach (JsonProperty prop in element.EnumerateObject())
		{
			foreach (string sensitive in sensitivePropertyNames)
			{
				Assert.False(
					prop.Name.Equals(sensitive, StringComparison.OrdinalIgnoreCase),
					$"Response JSON must not contain property '{prop.Name}' (matches sensitive field '{sensitive}').");
			}
		}

		// Check that sensitive string values are not present in the raw JSON body.
		Assert.DoesNotContain("admin", rawJson, StringComparison.Ordinal);
		Assert.DoesNotContain("secret", rawJson, StringComparison.Ordinal);
	}
}
