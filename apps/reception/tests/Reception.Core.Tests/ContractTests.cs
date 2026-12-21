using System.Net.Http.Json;
using Reception.Core;
using Xunit;

namespace Reception.Core.Tests;

/// <summary>環境変数 RECEPTION_IT_API があるときだけ動く（実APIに対する契約の確認）。無いときは実行をスキップする。</summary>
public sealed class FactIfApiAttribute : FactAttribute
{
    public FactIfApiAttribute()
    {
        if (string.IsNullOrEmpty(Environment.GetEnvironmentVariable("RECEPTION_IT_API")))
            Skip = "RECEPTION_IT_API（AUTH_MODE=dev で起動した API の URL）が未設定";
    }
}

public class ContractTests
{
    const string TeacherA = "00000000-0000-4000-8000-0000000000a1";
    const string TeacherC = "00000000-0000-4000-8000-0000000000a3";
    const string StudentA = "00000000-0000-4000-8000-000000000001";
    const string Class1 = "00000000-0000-7000-8000-0000000000c1";

    [FactIfApi]
    public async Task 実APIで_受付の一連の流れが通る()
    {
        var url = Environment.GetEnvironmentVariable("RECEPTION_IT_API")!;
        var http = new HttpClient { BaseAddress = new Uri(url) };
        var api = new ReceptionApi(http, new DevAuth(TeacherA));

        // 準備: 5分後に始まる補講の回を作る（受付は開始30分前から。判定はサーバ時刻）
        var jst = TimeSpan.FromHours(9);
        var start = DateTimeOffset.UtcNow.ToOffset(jst).AddMinutes(5);
        var end = start.AddMinutes(90);
        using (var req = new HttpRequestMessage(HttpMethod.Post, $"/api/v1/classes/{Class1}/sessions"))
        {
            req.Headers.Add("X-Dev-User", TeacherA);
            req.Content = JsonContent.Create(new { startDatetime = start.ToString("yyyy-MM-dd'T'HH:mm:ss'+09:00'"), endDatetime = end.ToString("yyyy-MM-dd'T'HH:mm:ss'+09:00'") });
            var res = await http.SendAsync(req);
            Assert.Equal(System.Net.HttpStatusCode.Created, res.StatusCode);
        }
        var uid = "IT-" + Guid.NewGuid().ToString("N");

        // 学生証登録モード: 学生証が未登録の学生に登録する
        var reg = new RegistrationController(api);
        await reg.LoadAsync();
        Assert.Contains(reg.Students, s => s.StudentId == StudentA);
        while (reg.Current!.StudentId != StudentA) reg.Skip();
        var o = await reg.OnCardAsync(CardEvent.Read(uid));
        Assert.Equal(ResultColor.Green, o!.Color);
        // 同じ学生証を別の学生に登録しようとすると、台帳の文言のエラー
        var other = reg.Students.First(s => s.StudentId != StudentA);
        var dup = await api.ListStudentsWithoutCardAsync();
        var ex = await Assert.ThrowsAsync<ApiException>(() => api.RegisterCardAsync(other.StudentId, uid));
        Assert.Equal(409, ex.Status);
        Assert.Equal("A_S0005_E000001", ex.MessageId);
        Assert.DoesNotContain(dup, s => s.StudentId == StudentA);

        // 受付: 授業回を取って自動で選び、開始、タッチ
        var c = new ReceptionController(api);
        await c.LoadSessionsAsync(DateTimeOffset.Now);
        Assert.NotNull(c.Selected);
        Assert.Equal("データベース", c.Selected!.SubjectName);
        await c.StartAsync();
        var d1 = await c.OnCardAsync(CardEvent.Read(uid));
        Assert.Equal(ResultColor.Green, d1!.Color); // 開始前なので出席
        Assert.Equal("A_S0001_I000001", d1.MessageId);
        Assert.StartsWith("学生Aさん", d1.Text);
        var d2 = await c.OnCardAsync(CardEvent.Read(uid));
        Assert.Equal(ResultColor.Blue, d2!.Color);
        Assert.Equal("A_S0001_I000002", d2.MessageId);
        var d3 = await c.OnCardAsync(CardEvent.Read("UNREGISTERED-" + uid));
        Assert.Equal("A_S0001_E000001", d3!.MessageId);
        Assert.Equal(ResultColor.Red, d3.Color);
        Assert.Equal("1 / 2", c.Progress);

        // 終了: 学生Bが欠課（自動）になる
        await c.StopAsync();
        Assert.Contains("1名を欠課（自動）で登録しました", c.Notice);
    }

    [FactIfApi]
    public async Task 実APIで_担当授業のない教員は授業回が空_学生は403()
    {
        var url = Environment.GetEnvironmentVariable("RECEPTION_IT_API")!;
        var http = new HttpClient { BaseAddress = new Uri(url) };
        var c = new ReceptionController(new ReceptionApi(http, new DevAuth(TeacherC)));
        await c.LoadSessionsAsync(DateTimeOffset.Now);
        Assert.Null(c.Selected);
        Assert.Equal(Messages.NoSessions, c.Notice);
        var e = await Assert.ThrowsAsync<ApiException>(() => new ReceptionApi(http, new DevAuth(StudentA)).ListSessionsAsync());
        Assert.Equal(403, e.Status);
        Assert.Equal("SYSCOMMON_E000101", e.MessageId);
        var e2 = await Assert.ThrowsAsync<ApiException>(() => new ReceptionApi(http, new DevAuth("nobody")).ListSessionsAsync());
        Assert.Equal(401, e2.Status);
    }
}
