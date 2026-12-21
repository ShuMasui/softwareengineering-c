namespace Reception.Core;

public enum ReceptionState { Idle, Receiving, Closed }

/// <summary>授業選択・受付（A_S0001_SD0001）の状態。判定ロジックは持たず、APIの結果を表示用にするだけ。</summary>
public sealed class ReceptionController
{
    readonly IReceptionApi _api;
    string? _token;

    public ReceptionController(IReceptionApi api) { _api = api; }

    public Countdown Countdown { get; } = new();
    public IReadOnlyList<SessionInfo> Sessions { get; private set; } = Array.Empty<SessionInfo>();
    public SessionInfo? Selected { get; private set; }
    public ReceptionState State { get; private set; } = ReceptionState.Idle;
    public int TouchedCount { get; private set; }
    public int EnrolledCount { get; private set; }
    public string? Notice { get; private set; }

    /// <summary>「32 / 40」</summary>
    public string Progress => $"{TouchedCount} / {EnrolledCount}";

    /// <summary>担当授業のうち今の時刻に合う授業回を取り、先頭を自動で選ぶ。受付中の回があればそれを優先する。</summary>
    public async Task LoadSessionsAsync(DateTimeOffset localNow, CancellationToken ct = default)
    {
        var list = await _api.ListSessionsAsync(ct);
        Countdown.Sync(list.ServerTime, localNow);
        Sessions = list.Sessions;
        Select(list.Sessions.FirstOrDefault(s => s.ReceptionStatus == 1) ?? list.Sessions.FirstOrDefault());
    }

    public void Select(SessionInfo? s)
    {
        if (State == ReceptionState.Receiving) return; // 受付中は授業を切り替えない
        Selected = s;
        TouchedCount = s?.TouchedCount ?? 0;
        EnrolledCount = s?.EnrolledCount ?? 0;
        State = s is { ReceptionStatus: 2 } ? ReceptionState.Closed : ReceptionState.Idle;
        Notice = s == null ? Messages.NoSessions : null;
        _token = null;
    }

    /// <summary>受付を開始する。受付中の授業回を開き直した場合も、トークンを発行し直して続けられる（受付アプリの再起動）。</summary>
    public async Task StartAsync(CancellationToken ct = default)
    {
        var s = Selected ?? throw new InvalidOperationException("授業回が選ばれていません");
        var r = await _api.StartAsync(s.SessionId, ct);
        _token = r.ReceptionToken;
        State = ReceptionState.Receiving;
        Notice = null;
    }

    public async Task StopAsync(CancellationToken ct = default)
    {
        var s = Selected ?? throw new InvalidOperationException("授業回が選ばれていません");
        var r = await _api.StopAsync(s.SessionId, ct);
        TouchedCount = r.TouchedCount;
        EnrolledCount = r.EnrolledCount;
        State = ReceptionState.Closed;
        _token = null;
        Notice = Messages.Stopped(r.AutoAbsentCount);
    }

    /// <summary>
    /// カードをかざしたときの処理。読み取り失敗はサーバへ送らない。受付中でなければ何も送らない（null）。
    /// 通信などの失敗は、画面に出す表示にして返す（例外を画面へ漏らさない）。
    /// </summary>
    public async Task<TouchDisplay?> OnCardAsync(CardEvent ev, CancellationToken ct = default)
    {
        if (State != ReceptionState.Receiving || Selected == null || _token == null) return null;
        if (ev.Failed) return TouchDisplay.ReadFailure();
        try
        {
            var r = await _api.TouchAsync(_token, Selected.SessionId, ev.Uid!, ct);
            TouchedCount = r.TouchedCount;
            EnrolledCount = r.EnrolledCount;
            Countdown.Sync(r.ServerTime, DateTimeOffset.Now);
            return TouchDisplay.From(r);
        }
        catch (ApiException e) when (e.Status == 403)
        {
            return TouchDisplay.Failure(Messages.Forbidden, Messages.ForbiddenId);
        }
        catch (Exception e) when (e is ApiException or HttpRequestException or TaskCanceledException)
        {
            return TouchDisplay.Failure(Messages.CommunicationFailed);
        }
    }

    public string CountdownText(DateTimeOffset localNow) =>
        Selected == null || State != ReceptionState.Receiving ? "" : Countdown.Text(Selected.StartDatetime, localNow);
}
