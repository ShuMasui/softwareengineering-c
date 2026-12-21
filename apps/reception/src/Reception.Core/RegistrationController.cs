namespace Reception.Core;

public sealed record RegistrationOutcome(string Text, ResultColor Color, ResultSound Sound);

/// <summary>学生証登録モード（A_S0005_SD0002）。学生を順に選び、学生証をかざして続けて登録する（R-05-1, R-05-4）。</summary>
public sealed class RegistrationController
{
    readonly IReceptionApi _api;
    readonly List<StudentInfo> _students = new();
    int _index;

    public RegistrationController(IReceptionApi api) { _api = api; }

    public IReadOnlyList<StudentInfo> Students => _students;
    public int Registered { get; private set; }
    public int Total { get; private set; }
    public StudentInfo? Current => _index < _students.Count ? _students[_index] : null;
    public bool Finished => Current == null;

    /// <summary>学生証が未登録の学生だけを取る。</summary>
    public async Task LoadAsync(CancellationToken ct = default)
    {
        _students.Clear();
        _students.AddRange(await _api.ListStudentsWithoutCardAsync(ct));
        _index = 0;
        Registered = 0;
        Total = _students.Count;
    }

    /// <summary>登録できなかった学生を飛ばす（別の学生に登録済みの学生証だった場合など）。</summary>
    public void Skip() { if (!Finished) _index++; }

    /// <summary>
    /// かざされた学生証を、いまの学生に登録する。成功したら自動で次の学生に進む。
    /// 別の学生に登録済み（409）は、学生を進めずエラーを出す。読み取り失敗はサーバへ送らない。
    /// </summary>
    public async Task<RegistrationOutcome?> OnCardAsync(CardEvent ev, CancellationToken ct = default)
    {
        var s = Current;
        if (s == null) return null;
        if (ev.Failed) return new(Messages.ReadFailed, ResultColor.Orange, ResultSound.Error);
        try
        {
            await _api.RegisterCardAsync(s.StudentId, ev.Uid!, ct);
        }
        catch (ApiException e) when (e.Status == 409)
        {
            return new(Messages.CardTaken, ResultColor.Red, ResultSound.Error);
        }
        catch (ApiException e) when (e.Status == 403)
        {
            return new(Messages.Forbidden, ResultColor.Red, ResultSound.Error);
        }
        catch (Exception e) when (e is ApiException or HttpRequestException or TaskCanceledException)
        {
            return new(Messages.CommunicationFailed, ResultColor.Red, ResultSound.Error);
        }
        Registered++;
        _index++;
        return new(Messages.CardRegistered(s.StudentName), ResultColor.Green, ResultSound.Success);
    }
}
