namespace Reception.Core;

public enum ResultColor { Green, Yellow, Red, Blue, Orange }
public enum ResultSound { Success, Error }

/// <summary>かざした直後に3秒出す表示。色と音は結果で決まる（設計書6.4）。</summary>
public sealed record TouchDisplay(string Text, ResultColor Color, ResultSound Sound, string? MessageId)
{
    public static readonly TimeSpan ShowFor = TimeSpan.FromSeconds(3);

    /// <summary>出席＝緑、遅刻＝黄、欠課・エラー＝赤、申告済み＝青。音は出席・遅刻・申告済みが成功音、それ以外はエラー音。</summary>
    public static TouchDisplay From(TouchResult r)
    {
        const int Accepted = 1, AlreadyTouched = 2;
        if (r.ResultDiv == AlreadyTouched) return new(r.Message, ResultColor.Blue, ResultSound.Success, r.MessageId);
        if (r.ResultDiv == Accepted)
            return r.AttendanceStatus switch
            {
                10 => new(r.Message, ResultColor.Green, ResultSound.Success, r.MessageId),
                20 => new(r.Message, ResultColor.Yellow, ResultSound.Success, r.MessageId),
                _ => new(r.Message, ResultColor.Red, ResultSound.Error, r.MessageId), // 欠課
            };
        return new(r.Message, ResultColor.Red, ResultSound.Error, r.MessageId);
    }

    /// <summary>読み取り失敗。サーバへは送らない。</summary>
    public static TouchDisplay ReadFailure() => new(Messages.ReadFailed, ResultColor.Orange, ResultSound.Error, Messages.ReadFailedId);

    public static TouchDisplay Failure(string text, string? id = null) => new(text, ResultColor.Red, ResultSound.Error, id);
}
