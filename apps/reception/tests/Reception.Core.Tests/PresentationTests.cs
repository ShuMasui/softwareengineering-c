using Reception.Core;
using Xunit;

namespace Reception.Core.Tests;

public class PresentationTests
{
    [Theory]
    [InlineData(1, 10, ResultColor.Green, ResultSound.Success)]
    [InlineData(1, 20, ResultColor.Yellow, ResultSound.Success)]
    [InlineData(1, 40, ResultColor.Red, ResultSound.Error)]
    [InlineData(2, null, ResultColor.Blue, ResultSound.Success)]
    [InlineData(7, null, ResultColor.Red, ResultSound.Error)]
    [InlineData(8, null, ResultColor.Red, ResultSound.Error)]
    [InlineData(9, null, ResultColor.Red, ResultSound.Error)]
    public void 結果の色と音(int div, int? status, ResultColor color, ResultSound sound)
    {
        var d = TouchDisplay.From(new TouchResult(div, "ID", "文言", status, 1, 2, FakeApi.Start));
        Assert.Equal(color, d.Color);
        Assert.Equal(sound, d.Sound);
        Assert.Equal("文言", d.Text); // 文言はサーバが返したものをそのまま出す
    }

    [Fact]
    public void 読み取り失敗はオレンジでエラー音_台帳の文言()
    {
        var d = TouchDisplay.ReadFailure();
        Assert.Equal(ResultColor.Orange, d.Color);
        Assert.Equal(ResultSound.Error, d.Sound);
        Assert.Equal("A_S0001_W000001", d.MessageId);
        Assert.Equal("読み取れませんでした。もう一度かざしてください", d.Text);
    }

    [Fact]
    public void 表示は3秒() => Assert.Equal(TimeSpan.FromSeconds(3), TouchDisplay.ShowFor);
}

public class CountdownTests
{
    static readonly DateTimeOffset Start = FakeApi.Start;

    [Theory]
    [InlineData(-10, "遅刻まであと10分")]
    [InlineData(-1, "遅刻まであと1分")]
    [InlineData(0, "遅刻まであと1分")]       // 開始ちょうどはまだ出席
    [InlineData(1, "欠課まであと14分")]
    [InlineData(15, "欠課まであと1分")]      // 15分ちょうどは遅刻
    [InlineData(16, "—（これ以降は欠課）")]
    public void 分で表示する(int minutesFromStart, string expected)
    {
        var c = new Countdown();
        Assert.Equal(expected, c.Text(Start, Start.AddMinutes(minutesFromStart)));
    }

    [Fact]
    public void 秒の端数は切り上げ()
    {
        var c = new Countdown();
        Assert.Equal("遅刻まであと2分", c.Text(Start, Start.AddSeconds(-61)));
        Assert.Equal("欠課まであと1分", c.Text(Start, Start.AddMinutes(14).AddSeconds(1)));
    }

    [Fact]
    public void サーバ時刻で端末の時計のずれを補正する()
    {
        var c = new Countdown();
        // 端末の時計は5分進んでいる。サーバは 08:55、端末は 09:00。
        var local = Start;
        c.Sync(Start.AddMinutes(-5), local);
        Assert.Equal("遅刻まであと5分", c.Text(Start, local));
        // 端末で2分たてば、サーバ側でも2分たった扱い
        Assert.Equal("遅刻まであと3分", c.Text(Start, local.AddMinutes(2)));
    }
}
