namespace Reception.Core;

/// <summary>受付アプリが使うAPI。DB・認証・メールに接続するのはWebアプリのAPIだけ（設計書3章）。</summary>
public interface IReceptionApi
{
    Task<SessionList> ListSessionsAsync(CancellationToken ct = default);
    Task<StartResult> StartAsync(string sessionId, CancellationToken ct = default);
    Task<StopResult> StopAsync(string sessionId, CancellationToken ct = default);
    Task<TouchResult> TouchAsync(string receptionToken, string sessionId, string cardUid, CancellationToken ct = default);
    Task<IReadOnlyList<StudentInfo>> ListStudentsWithoutCardAsync(CancellationToken ct = default);
    Task RegisterCardAsync(string studentId, string cardUid, CancellationToken ct = default);
}
