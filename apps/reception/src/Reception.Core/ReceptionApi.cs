using System.Net.Http.Json;
using System.Text.Json;

namespace Reception.Core;

/// <summary>API の呼び出し。認証は <see cref="IAuthHeaderProvider"/> に隔離する（Cognito は最終フェーズ。ENG-005）。</summary>
public sealed class ReceptionApi : IReceptionApi
{
    public const string ReceptionTokenHeader = "X-Reception-Token";
    static readonly JsonSerializerOptions Json = new(JsonSerializerDefaults.Web);
    readonly HttpClient _http;
    readonly IAuthHeaderProvider _auth;

    public ReceptionApi(HttpClient http, IAuthHeaderProvider auth) { _http = http; _auth = auth; }

    public Task<SessionList> ListSessionsAsync(CancellationToken ct = default) =>
        SendAsync<SessionList>(HttpMethod.Get, "/api/v1/reception/sessions", null, null, ct);

    public Task<StartResult> StartAsync(string sessionId, CancellationToken ct = default) =>
        SendAsync<StartResult>(HttpMethod.Post, $"/api/v1/reception/sessions/{Uri.EscapeDataString(sessionId)}/start", null, null, ct);

    public Task<StopResult> StopAsync(string sessionId, CancellationToken ct = default) =>
        SendAsync<StopResult>(HttpMethod.Post, $"/api/v1/reception/sessions/{Uri.EscapeDataString(sessionId)}/stop", null, null, ct);

    public Task<TouchResult> TouchAsync(string receptionToken, string sessionId, string cardUid, CancellationToken ct = default) =>
        SendAsync<TouchResult>(HttpMethod.Post, "/api/v1/reception/touches", new { sessionId, cardUid },
            new() { [ReceptionTokenHeader] = receptionToken }, ct);

    public async Task<IReadOnlyList<StudentInfo>> ListStudentsWithoutCardAsync(CancellationToken ct = default)
    {
        var r = await SendAsync<StudentList>(HttpMethod.Get, "/api/v1/students?card=none", null, null, ct);
        return r.Students;
    }

    public Task RegisterCardAsync(string studentId, string cardUid, CancellationToken ct = default) =>
        SendAsync<object>(HttpMethod.Post, $"/api/v1/students/{Uri.EscapeDataString(studentId)}/cards", new { cardUid }, null, ct);

    sealed record StudentList(IReadOnlyList<StudentInfo> Students);
    sealed record ErrorBody(string? MessageId, string? Message);

    async Task<T> SendAsync<T>(HttpMethod method, string path, object? body, Dictionary<string, string>? headers, CancellationToken ct)
    {
        using var req = new HttpRequestMessage(method, path);
        _auth.Apply(req);
        if (headers != null) foreach (var (k, v) in headers) req.Headers.TryAddWithoutValidation(k, v);
        if (body != null) req.Content = JsonContent.Create(body, options: Json);
        using var res = await _http.SendAsync(req, ct).ConfigureAwait(false);
        if (!res.IsSuccessStatusCode)
        {
            ErrorBody? e = null;
            try { e = await res.Content.ReadFromJsonAsync<ErrorBody>(Json, ct).ConfigureAwait(false); } catch (JsonException) { }
            throw new ApiException((int)res.StatusCode, e?.MessageId, e?.Message);
        }
        if (res.StatusCode == System.Net.HttpStatusCode.NoContent || res.Content.Headers.ContentLength == 0) return default!;
        if (typeof(T) == typeof(object)) return default!; // 本文を使わない呼び出し（学生証の登録）
        return (await res.Content.ReadFromJsonAsync<T>(Json, ct).ConfigureAwait(false))!;
    }
}
