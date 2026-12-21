using System.Net;
using System.Text;
using Reception.Core;

namespace Reception.Core.Tests;

public sealed class FakeApi : IReceptionApi
{
    public static readonly DateTimeOffset Start = new(2026, 11, 16, 9, 0, 0, TimeSpan.FromHours(9));
    public SessionList Sessions = new(Start.AddMinutes(-10), new[] { Session() });
    public Func<TouchResult> OnTouch = () => Touch(1, "A_S0001_I000001", "青木 一郎さん　出席", 10);
    public Exception? TouchError, RegisterError, StartError;
    public List<(string token, string session, string uid)> Touches = new();
    public List<(string student, string uid)> Registered = new();
    public List<string> Calls = new();
    public List<StudentInfo> Students = new();
    public int AutoAbsent = 3;

    public static SessionInfo Session(int status = 0, int touched = 0, int enrolled = 40, string id = "s1") =>
        new(id, "c1", "データベース", "3-201", Start, Start.AddMinutes(90), 1, status, touched, enrolled, false);

    public static TouchResult Touch(int div, string id, string msg, int? status, int touched = 1, int enrolled = 40) =>
        new(div, id, msg, status, touched, enrolled, Start);

    public Task<SessionList> ListSessionsAsync(CancellationToken ct = default) { Calls.Add("list"); return Task.FromResult(Sessions); }
    public Task<StartResult> StartAsync(string sessionId, CancellationToken ct = default)
    {
        Calls.Add("start");
        if (StartError != null) throw StartError;
        return Task.FromResult(new StartResult(sessionId, "tok-" + sessionId, Start));
    }
    public Task<StopResult> StopAsync(string sessionId, CancellationToken ct = default) { Calls.Add("stop"); return Task.FromResult(new StopResult(37, 40, AutoAbsent)); }
    public Task<TouchResult> TouchAsync(string receptionToken, string sessionId, string cardUid, CancellationToken ct = default)
    {
        Calls.Add("touch");
        Touches.Add((receptionToken, sessionId, cardUid));
        if (TouchError != null) throw TouchError;
        return Task.FromResult(OnTouch());
    }
    public Task<IReadOnlyList<StudentInfo>> ListStudentsWithoutCardAsync(CancellationToken ct = default) => Task.FromResult<IReadOnlyList<StudentInfo>>(Students);
    public Task RegisterCardAsync(string studentId, string cardUid, CancellationToken ct = default)
    {
        Calls.Add("register");
        if (RegisterError != null) throw RegisterError;
        Registered.Add((studentId, cardUid));
        return Task.CompletedTask;
    }
}

/// <summary>HTTP の応答を差し替える。届いた要求も覚える。</summary>
public sealed class StubHandler : HttpMessageHandler
{
    public List<(HttpRequestMessage req, string body)> Requests = new();
    public Func<HttpRequestMessage, HttpResponseMessage> Reply = _ => new HttpResponseMessage(HttpStatusCode.OK) { Content = Json("{}") };
    public static StringContent Json(string s) => new(s, Encoding.UTF8, "application/json");
    protected override async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken ct)
    {
        Requests.Add((request, request.Content == null ? "" : await request.Content.ReadAsStringAsync(ct)));
        return Reply(request);
    }
}
