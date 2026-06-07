using System.Text.Json;
using System.Text.Json.Serialization;
using Microsoft.AspNetCore.Diagnostics;
using Microsoft.AspNetCore.HttpLogging;
using Microsoft.AspNetCore.HttpOverrides;
using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Options;
using Quicksand.Server.BackgroundServices;
using Quicksand.Server.Configuration;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

// Enable WebSocket support (required for AgentController shell proxy and GuacController)
// Must be called before app.UseRouting() / app.MapControllers().

WebApplicationBuilder builder = WebApplication.CreateBuilder(args);

// Bind strongly-typed settings from appsettings.json / environment variables
builder.Services.Configure<AppSettings>(
    builder.Configuration.GetSection(AppSettings.SectionName));

// Register QuicksandDbContext with scoped lifetime using the Npgsql EF Core provider.
// The connection string is read from AppSettings.PostgresUri.
// DeploymentStatus is mapped to the PostgreSQL "deployment_status" native enum using
// snake_case label translation (e.g., C# "Deploying" → PostgreSQL "deploying").
builder.Services.AddDbContext<QuicksandDbContext>((serviceProvider, options) =>
{
    AppSettings settings = serviceProvider.GetRequiredService<IOptions<AppSettings>>().Value;
    options.UseNpgsql(settings.PostgresUri, npgsqlOptions =>
    {
        // Reuse the single shared translator instance (see QuicksandDbContext.EnumNameTranslator).
        // Passing a fresh instance here changes EF's service-provider cache key on every build
        // and triggers ManyServiceProvidersCreatedWarning.
        npgsqlOptions.MapEnum<DeploymentStatus>("deployment_status", nameTranslator: QuicksandDbContext.EnumNameTranslator);
    });
});

// Register IConfigManager as a singleton. The concrete ConfigManager holds a
// ReaderWriterLockSlim and is IDisposable — the DI container disposes it on shutdown.
builder.Services.AddSingleton<IConfigManager, ConfigManager>();

// ---------------------------------------------------------------------------
// Named HttpClient "proxmox"
// ---------------------------------------------------------------------------
// The Proxmox REST API uses a PVEAPIToken authorization header of the form:
//   PVEAPIToken=<tokenId>=<secret>
// TLS certificate verification is bypassed when AppSettings.IgnoreProxmoxTls is true
// (intended for development/lab environments with self-signed certificates).
// Microsoft.Extensions.Http.Resilience retry and timeout policies are applied via
// AddStandardResilienceHandler() which provides sensible defaults out of the box.
builder.Services.AddHttpClient("proxmox", (serviceProvider, client) =>
{
    AppSettings settings = serviceProvider.GetRequiredService<IOptions<AppSettings>>().Value;

    // Ensure the base address ends with a trailing slash so relative paths resolve correctly.
    string baseAddress = settings.ProxmoxApi.TrimEnd('/') + "/api2/json/";
    client.BaseAddress = new Uri(baseAddress);

    // Proxmox expects a raw "PVEAPIToken=<id>=<secret>" header value without the standard
    // "scheme parameter" split, so we must bypass the typed Authorization header API.
    var tokenValue = $"PVEAPIToken={settings.ProxmoxTokenId}={settings.ProxmoxSecret}";
    client.DefaultRequestHeaders.TryAddWithoutValidation("Authorization", tokenValue);
})
.ConfigurePrimaryHttpMessageHandler(serviceProvider =>
{
    AppSettings settings = serviceProvider.GetRequiredService<IOptions<AppSettings>>().Value;
    return new HttpClientHandler
    {
        // Bypass TLS certificate verification when IgnoreProxmoxTls is true.
        // This is intentional for lab/development Proxmox instances that use
        // self-signed certificates.
        ServerCertificateCustomValidationCallback = settings.IgnoreProxmoxTls
            ? HttpClientHandler.DangerousAcceptAnyServerCertificateValidator
            : null,
    };
})
.AddStandardResilienceHandler(); // Retry + timeout via Microsoft.Extensions.Http.Resilience

// Register IProxmoxClient as a singleton. ProxmoxClient is stateless — it creates a new
// HttpClient per call via IHttpClientFactory, so singleton lifetime is safe.
builder.Services.AddSingleton<IProxmoxClient, ProxmoxClient>();

// Register IEventService as a singleton. EventService uses IServiceScopeFactory internally
// to create a short-lived scope per log call, so it is safe to register as a singleton
// even though QuicksandDbContext has scoped lifetime.
builder.Services.AddSingleton<IEventService, EventService>();

// Register TaskSyncService as a hosted background service. It polls Proxmox every 5 seconds
// and drives the deployment state machine. Uses IServiceScopeFactory to resolve a scoped
// QuicksandDbContext per tick.
builder.Services.AddHostedService<TaskSyncService>();

// ---------------------------------------------------------------------------
// Named HttpClient "agent"
// ---------------------------------------------------------------------------
// The in-VM agent listens on port 8082. No special auth headers are required —
// the agent is only reachable from within the Proxmox network. A short timeout
// is applied so that requests to unreachable VMs fail fast with 503 rather than
// hanging indefinitely.
builder.Services.AddHttpClient("agent", client =>
{
    client.Timeout = TimeSpan.FromSeconds(10);
});

// Register AgentProxyService as a singleton. It is stateless —
// it creates HttpClient instances via IHttpClientFactory and ClientWebSocket per
// request, so singleton lifetime is safe.
builder.Services.AddSingleton<AgentProxyService>();

// Register GuacamoleProxyService as a singleton. It holds the
// in-memory session store (ConcurrentDictionary) and is stateless beyond that —
// each ProxyAsync call opens its own TcpClient to guacd, so singleton lifetime is safe.
builder.Services.AddSingleton<GuacamoleProxyService>();

// ---------------------------------------------------------------------------
// Forwarded headers
// ---------------------------------------------------------------------------
// Configures ASP.NET Core to trust X-Forwarded-For and X-Forwarded-Proto headers
// forwarded by a reverse proxy (e.g. nginx, Traefik). This makes the real client
// IP available via HttpContext.Connection.RemoteIpAddress throughout the pipeline.
// UseForwardedHeaders() must be placed at the very top of the middleware pipeline
// (before UseExceptionHandler) so that all subsequent middleware sees the real IP.
builder.Services.Configure<ForwardedHeadersOptions>(options =>
{
    options.ForwardedHeaders = ForwardedHeaders.XForwardedFor | ForwardedHeaders.XForwardedProto;
});

// ---------------------------------------------------------------------------
// HTTP request logging
// ---------------------------------------------------------------------------
// Configures the built-in ASP.NET Core HTTP logging middleware to record the
// request method, path, response status code, and request duration. Log output
// goes to the configured ILogger providers (console, etc.).
builder.Services.AddHttpLogging(logging =>
{
    logging.LoggingFields =
        HttpLoggingFields.RequestMethod |
        HttpLoggingFields.RequestPath |
        HttpLoggingFields.ResponseStatusCode |
        HttpLoggingFields.Duration;
});

// ---------------------------------------------------------------------------
// ProblemDetails service
// ---------------------------------------------------------------------------
// Registers the built-in ProblemDetails service so that non-success HTTP status
// codes (e.g. 404 from routing, 405 Method Not Allowed) that don't already have
// a response body are automatically given a ProblemDetails (RFC 7807) body.
// The [ApiController] attribute on controllers handles 400 validation errors
// with ValidationProblemDetails automatically — no extra configuration needed.
builder.Services.AddProblemDetails();

// ---------------------------------------------------------------------------
// CORS policy
// ---------------------------------------------------------------------------
// A named "DevelopmentCors" policy is registered here but only applied to the
// middleware pipeline when AppSettings.Environment == "development".
// .SetIsOriginAllowed(_ => true) is used instead of .AllowAnyOrigin() because
// ASP.NET Core does not allow combining .AllowAnyOrigin() with .AllowCredentials().
builder.Services.AddCors(options =>
{
    options.AddPolicy("DevelopmentCors", policy =>
    {
        policy
            .SetIsOriginAllowed(_ => true)
            .AllowAnyMethod()
            .AllowAnyHeader()
            .AllowCredentials();
    });
});

// Add services to the container.
// The original Go API serialized JSON using snake_case keys (struct tags) and lowercase
// enum values. Match that contract so the existing Vue client binds correctly:
//   - PropertyNamingPolicy = SnakeCaseLower  → user_id, template_id, created_at, template_name…
//   - JsonStringEnumConverter(SnakeCaseLower) → enum values like "deploying", "running"
// Types that carry explicit [JsonPropertyName] (e.g. QuicksandConfig) keep those names,
// which preserves the camelCase config.json shape.
builder.Services.AddControllers().AddJsonOptions(options =>
{
    options.JsonSerializerOptions.PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower;
    options.JsonSerializerOptions.DictionaryKeyPolicy = JsonNamingPolicy.SnakeCaseLower;
    options.JsonSerializerOptions.Converters.Add(new JsonStringEnumConverter(JsonNamingPolicy.SnakeCaseLower));
});

WebApplication app = builder.Build();

// Apply pending EF Core migrations before the app starts serving requests.
// This ensures the database schema is always up to date on startup.
// Set SkipMigrations=true (env var or config) to bypass this — useful when pointing
// at a database whose schema already exists (e.g. one created by the old Go server),
// where MigrateAsync would otherwise fail trying to re-create existing objects.
if (app.Configuration.GetValue<bool>("SkipMigrations"))
{
    app.Logger.LogWarning("SkipMigrations is set — skipping EF Core migrations. " +
        "The existing database schema is assumed to match the EF Core model.");
}
else
{
    using IServiceScope scope = app.Services.CreateScope();
    var db = scope.ServiceProvider.GetRequiredService<QuicksandDbContext>();
    await db.Database.MigrateAsync();
}

// Load runtime configuration from config.json before the app starts serving requests.
// IConfigManager.Get() will throw InvalidOperationException until this completes.
var configManager = app.Services.GetRequiredService<IConfigManager>();
await configManager.LoadAsync("config.json");

// ---------------------------------------------------------------------------
// Forwarded headers middleware (Requirement 17.3 — real IP)
// ---------------------------------------------------------------------------
// Must be placed at the very top of the pipeline so that the real client IP
// (from X-Forwarded-For) is available to all subsequent middleware, including
// the exception handler and request logger.
app.UseForwardedHeaders();

// ---------------------------------------------------------------------------
// Global exception handler
// ---------------------------------------------------------------------------
// Catches all unhandled exceptions and returns HTTP 500 with a ProblemDetails
// body (RFC 7807 format) so clients always receive a machine-readable error.
// Must be placed early in the pipeline — before routing and controllers — so
// that exceptions thrown by any subsequent middleware are also caught.
app.UseExceptionHandler(exceptionHandlerApp =>
{
    exceptionHandlerApp.Run(async context =>
    {
        var exceptionFeature = context.Features.Get<IExceptionHandlerFeature>();
        Exception? exception = exceptionFeature?.Error;

        var problemDetails = new ProblemDetails
        {
            Type = "https://tools.ietf.org/html/rfc7807",
            Title = "An unexpected error occurred.",
            Status = StatusCodes.Status500InternalServerError,
            Detail = exception?.Message ?? "An internal server error occurred.",
        };

        context.Response.StatusCode = StatusCodes.Status500InternalServerError;
        context.Response.ContentType = "application/problem+json";

        await context.Response.WriteAsJsonAsync(problemDetails);
    });
});

// ---------------------------------------------------------------------------
// HTTP request logging middleware
// ---------------------------------------------------------------------------
// Logs request method, path, response status code, and duration for every
// request. Placed after UseExceptionHandler so that exceptions are caught
// before the log entry is written, and the status code reflects the error
// response rather than an unhandled exception.
app.UseHttpLogging();

// ---------------------------------------------------------------------------
// Request ID middleware
// ---------------------------------------------------------------------------
// ASP.NET Core automatically assigns a unique trace identifier to every request
// via HttpContext.TraceIdentifier. This inline middleware exposes it as the
// X-Request-Id response header so clients can correlate requests with server logs.
app.Use(async (context, next) =>
{
    context.Response.Headers["X-Request-Id"] = context.TraceIdentifier;
    await next(context);
});

// ---------------------------------------------------------------------------
// Status code pages
// ---------------------------------------------------------------------------
// Ensures that status codes like 404 (produced by routing, not by controllers)
// also receive a ProblemDetails response body. Must come after UseExceptionHandler
// and before routing/controllers so it can intercept bare status-code responses.
app.UseStatusCodePages();

// Apply CORS middleware only in development 
AppSettings appSettings = app.Services.GetRequiredService<IOptions<AppSettings>>().Value;
if (appSettings.Environment == "development")
{
    app.UseCors("DevelopmentCors");
}

app.UseAuthorization();
app.UseWebSockets();
app.MapControllers();

app.Run();

// Make Program accessible for WebApplicationFactory in integration tests
public partial class Program { }
