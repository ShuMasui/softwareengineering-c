namespace Reception.Core;

/// <summary>
/// 判定の切替までの残り時間。判定そのものはサーバがサーバ時刻で行う。ここは表示だけで、
/// 応答の serverTime との差でアプリの時計を補正する（教室PCの時計がずれていても表示がずれない）。
/// </summary>
public sealed class Countdown
{
    public static readonly TimeSpan LateWindow = TimeSpan.FromMinutes(15); // 開始後15分00秒まで遅刻

    TimeSpan _offset = TimeSpan.Zero;

    /// <summary>サーバ時刻を受け取ったとき、その時点の端末の時刻との差を覚える。</summary>
    public void Sync(DateTimeOffset serverTime, DateTimeOffset localNow) => _offset = serverTime - localNow;

    public DateTimeOffset ServerNow(DateTimeOffset localNow) => localNow + _offset;

    public string Text(DateTimeOffset start, DateTimeOffset localNow)
    {
        var now = ServerNow(localNow);
        if (now <= start) return $"遅刻まであと{Minutes(start - now)}";
        var lateEnd = start + LateWindow;
        if (now <= lateEnd) return $"欠課まであと{Minutes(lateEnd - now)}";
        return "—（これ以降は欠課）";
    }

    /// <summary>残り時間の表示。切り上げた分で出す（残り30秒でも「1分」）。</summary>
    static string Minutes(TimeSpan span)
    {
        var m = (int)Math.Ceiling(span.TotalMinutes);
        return m <= 1 ? "1分" : $"{m}分";
    }
}
