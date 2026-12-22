namespace Reception.Core;

/// <summary>カードをかざした出来事。読めたら Uid、読めなかったら Failed。</summary>
public sealed record CardEvent(string? Uid)
{
    public bool Failed => Uid == null;
    public static CardEvent Read(string uid) => new(uid);
    public static CardEvent Failure() => new((string?)null);
    public override string ToString() => Failed ? "CardEvent(失敗)" : "CardEvent(***)"; // カードIDはログにも出さない
}

/// <summary>学生証リーダー（PC/SC）。実機がなくても試せるよう抽象にしてある。</summary>
public interface ICardReader : IDisposable
{
    event Action<CardEvent> CardPresented;
    void Start();
    void Stop();
}

/// <summary>試験用・デモ用。Present を呼ぶと、かざしたことになる。</summary>
public sealed class FakeCardReader : ICardReader
{
    public event Action<CardEvent>? CardPresented;
    public bool Running { get; private set; }
    public void Start() => Running = true;
    public void Stop() => Running = false;
    public void Present(string uid) { if (Running) CardPresented?.Invoke(CardEvent.Read(uid)); }
    public void PresentFailure() { if (Running) CardPresented?.Invoke(CardEvent.Failure()); }
    public void Dispose() => Stop();
}
