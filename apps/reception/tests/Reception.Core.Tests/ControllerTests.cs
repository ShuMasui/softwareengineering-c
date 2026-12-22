using System.Net.Http;
using Reception.Core;
using Xunit;

namespace Reception.Core.Tests;

public class ReceptionControllerTests
{
    static readonly DateTimeOffset Now = FakeApi.Start.AddMinutes(-10);

    static async Task<(ReceptionController c, FakeApi api)> Started(Action<FakeApi>? setup = null)
    {
        var api = new FakeApi();
        setup?.Invoke(api);
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        await c.StartAsync();
        return (c, api);
    }

    [Fact]
    public async Task 授業回を取って_先頭を自動で選ぶ()
    {
        var api = new FakeApi { Sessions = new(FakeApi.Start, new[] { FakeApi.Session(id: "a"), FakeApi.Session(id: "b") }) };
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Equal("a", c.Selected!.SessionId);
        Assert.Equal(ReceptionState.Idle, c.State);
        Assert.Equal("0 / 40", c.Progress);
    }

    [Fact]
    public async Task 受付中の回があれば_それを選び_受付中から続ける()
    {
        var api = new FakeApi { Sessions = new(FakeApi.Start, new[] { FakeApi.Session(id: "a"), FakeApi.Session(status: 1, touched: 12, id: "b") }) };
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Equal("b", c.Selected!.SessionId);
        Assert.Equal("12 / 40", c.Progress);
    }

    [Fact]
    public async Task 授業回がなければ_案内を出し_受付を始められない()
    {
        var api = new FakeApi { Sessions = new(FakeApi.Start, Array.Empty<SessionInfo>()) };
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Null(c.Selected);
        Assert.Equal(Messages.NoSessions, c.Notice);
        await Assert.ThrowsAsync<InvalidOperationException>(() => c.StartAsync());
    }

    [Fact]
    public async Task 締切済みの回は_受付を始めない状態になる()
    {
        var api = new FakeApi { Sessions = new(FakeApi.Start, new[] { FakeApi.Session(status: 2, touched: 38) }) };
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Equal(ReceptionState.Closed, c.State);
    }

    [Fact]
    public async Task 受付開始前にかざしても_サーバへ送らない()
    {
        var api = new FakeApi();
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Null(await c.OnCardAsync(CardEvent.Read("UID")));
        Assert.DoesNotContain("touch", api.Calls);
    }

    [Fact]
    public async Task かざすと_授業回ID_カードID_受付トークンを送り_結果を人数に反映する()
    {
        var (c, api) = await Started(a => a.OnTouch = () => FakeApi.Touch(1, "A_S0001_I000001", "青木 一郎さん　出席", 10, touched: 32));
        var d = await c.OnCardAsync(CardEvent.Read("UID-1"));
        Assert.Equal(ResultColor.Green, d!.Color);
        Assert.Equal("青木 一郎さん　出席", d.Text);
        Assert.Equal(("tok-s1", "s1", "UID-1"), api.Touches.Single());
        Assert.Equal("32 / 40", c.Progress);
    }

    [Fact]
    public async Task 読み取り失敗は_サーバへ送らず_もう一度かざしてくださいを出す()
    {
        var (c, api) = await Started();
        var d = await c.OnCardAsync(CardEvent.Failure());
        Assert.Equal(ResultColor.Orange, d!.Color);
        Assert.Equal("A_S0001_W000001", d.MessageId);
        Assert.Empty(api.Touches);
    }

    [Fact]
    public async Task 申告済みや未登録は_サーバの文言と色で出す()
    {
        var (c, _) = await Started(a => a.OnTouch = () => FakeApi.Touch(2, "A_S0001_I000002", "青木 一郎さんは申告済みです", null));
        Assert.Equal(ResultColor.Blue, (await c.OnCardAsync(CardEvent.Read("U")))!.Color);
        var (c2, _) = await Started(a => a.OnTouch = () => FakeApi.Touch(8, "A_S0001_E000001", "登録されていない学生証です。担当の先生に申し出てください", null));
        var d = await c2.OnCardAsync(CardEvent.Read("U"));
        Assert.Equal(ResultColor.Red, d!.Color);
        Assert.Equal("A_S0001_E000001", d.MessageId);
    }

    [Fact]
    public async Task 通信に失敗しても例外を画面へ出さず_受付は続く()
    {
        var (c, api) = await Started(a => a.TouchError = new HttpRequestException("down"));
        var d = await c.OnCardAsync(CardEvent.Read("U"));
        Assert.Equal(Messages.CommunicationFailed, d!.Text);
        Assert.Equal(ResultColor.Red, d.Color);
        Assert.Equal(ReceptionState.Receiving, c.State);
        api.TouchError = null; // 回復したら、次のタッチは通る
        Assert.Equal(ResultColor.Green, (await c.OnCardAsync(CardEvent.Read("U")))!.Color);
    }

    [Fact]
    public async Task 権限エラーは台帳の文言()
    {
        var (c, _) = await Started(a => a.TouchError = new ApiException(403, "SYSCOMMON_E000101", "x"));
        var d = await c.OnCardAsync(CardEvent.Read("U"));
        Assert.Equal("SYSCOMMON_E000101", d!.MessageId);
    }

    [Fact]
    public async Task 受付を終了すると_欠課にした人数を案内し_以後のタッチは送らない()
    {
        var (c, api) = await Started();
        await c.StopAsync();
        Assert.Equal(ReceptionState.Closed, c.State);
        Assert.Equal("受付を終了しました。3名を欠課（自動）で登録しました。", c.Notice);
        Assert.Equal("37 / 40", c.Progress);
        Assert.Null(await c.OnCardAsync(CardEvent.Read("U")));
        Assert.DoesNotContain("touch", api.Calls);
    }

    [Fact]
    public async Task 受付中は授業を切り替えられない()
    {
        var (c, _) = await Started();
        c.Select(FakeApi.Session(id: "other"));
        Assert.Equal("s1", c.Selected!.SessionId);
    }

    [Fact]
    public async Task 受付を開始できなければ_受付中にならない()
    {
        var api = new FakeApi { StartError = new ApiException(409, "A_S0001_E000004", "受付を開始できません") };
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        var e = await Assert.ThrowsAsync<ApiException>(() => c.StartAsync());
        Assert.Equal("A_S0001_E000004", e.MessageId);
        Assert.Equal(ReceptionState.Idle, c.State);
    }

    [Fact]
    public async Task 残り時間は受付中だけ出す()
    {
        var api = new FakeApi();
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(Now);
        Assert.Equal("", c.CountdownText(Now));
        await c.StartAsync();
        Assert.Equal("遅刻まであと10分", c.CountdownText(Now));
    }
}

public class RegistrationControllerTests
{
    static StudentInfo S(string id, string name) => new(id, "23" + id, name, id + "@example.ac.jp", false);

    static async Task<(RegistrationController c, FakeApi api)> Loaded()
    {
        var api = new FakeApi { Students = { S("1", "学生A"), S("2", "学生B"), S("3", "学生C") } };
        var c = new RegistrationController(api);
        await c.LoadAsync();
        return (c, api);
    }

    [Fact]
    public async Task 登録できると_自動で次の学生に進む()
    {
        var (c, api) = await Loaded();
        Assert.Equal("学生A", c.Current!.StudentName);
        var o = await c.OnCardAsync(CardEvent.Read("UID-A"));
        Assert.Equal("学生Aさん　学生証を登録しました", o!.Text);
        Assert.Equal(ResultColor.Green, o.Color);
        Assert.Equal(("1", "UID-A"), api.Registered.Single());
        Assert.Equal("学生B", c.Current!.StudentName);
        Assert.Equal(1, c.Registered);
        Assert.Equal(3, c.Total);
    }

    [Fact]
    public async Task 別の学生に登録済みなら_進まずエラーを出し_飛ばせる()
    {
        var (c, _) = await Loaded();
        c.Skip(); // 学生Aは飛ばして学生Bから
        var (c2, api2) = await Loaded();
        api2.RegisterError = new ApiException(409, "A_S0005_E000001", null);
        var o = await c2.OnCardAsync(CardEvent.Read("UID-X"));
        Assert.Equal("この学生証は別の学生に登録済みです", o!.Text);
        Assert.Equal(ResultColor.Red, o.Color);
        Assert.Equal("学生A", c2.Current!.StudentName); // 同じ学生のまま
        Assert.Equal(0, c2.Registered);
        c2.Skip();
        Assert.Equal("学生B", c2.Current!.StudentName);
    }

    [Fact]
    public async Task 読み取り失敗は送らない()
    {
        var (c, api) = await Loaded();
        var o = await c.OnCardAsync(CardEvent.Failure());
        Assert.Equal(ResultColor.Orange, o!.Color);
        Assert.Empty(api.Registered);
        Assert.Equal("学生A", c.Current!.StudentName);
    }

    [Fact]
    public async Task 全員の登録が終わると_終わりになる()
    {
        var (c, _) = await Loaded();
        for (var i = 0; i < 3; i++) await c.OnCardAsync(CardEvent.Read("U" + i));
        Assert.True(c.Finished);
        Assert.Null(await c.OnCardAsync(CardEvent.Read("U9")));
        Assert.Equal(3, c.Registered);
    }

    [Fact]
    public async Task 通信の失敗は_エラー表示にして進まない()
    {
        var (c, api) = await Loaded();
        api.RegisterError = new HttpRequestException();
        var o = await c.OnCardAsync(CardEvent.Read("U"));
        Assert.Equal(Messages.CommunicationFailed, o!.Text);
        Assert.Equal("学生A", c.Current!.StudentName);
    }
}
