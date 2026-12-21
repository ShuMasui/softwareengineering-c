using System.Net;
using Reception.Core;
using Xunit;

namespace Reception.Core.Tests;

public class ApiTests
{
    static (ReceptionApi api, StubHandler h) Make()
    {
        var h = new StubHandler();
        return (new ReceptionApi(new HttpClient(h) { BaseAddress = new Uri("http://api.test") }, new DevAuth("teacher-1")), h);
    }

    [Fact]
    public async Task 受付授業回の一覧を読み_認証ヘッダを付ける()
    {
        var (api, h) = Make();
        h.Reply = _ => new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = StubHandler.Json("""
            {"serverTime":"2026-11-16T08:50:00+09:00","sessions":[{"sessionId":"s1","classId":"c1","subjectName":"データベース","roomName":"3-201",
             "startDatetime":"2026-11-16T09:00:00+09:00","endDatetime":"2026-11-16T10:30:00+09:00","sessionDiv":1,"receptionStatus":0,
             "touchedCount":0,"enrolledCount":40,"notConducted":false}]}
            """),
        };
        var r = await api.ListSessionsAsync();
        Assert.Equal("s1", r.Sessions[0].SessionId);
        Assert.Equal(40, r.Sessions[0].EnrolledCount);
        Assert.Equal(new DateTimeOffset(2026, 11, 16, 8, 50, 0, TimeSpan.FromHours(9)), r.ServerTime);
        var (req, _) = h.Requests[0];
        Assert.Equal("/api/v1/reception/sessions", req.RequestUri!.AbsolutePath);
        Assert.Equal("teacher-1", req.Headers.GetValues("X-Dev-User").Single());
    }

    [Fact]
    public async Task 申告は_授業回ID_カードID_を本文で_受付トークンをヘッダで送る()
    {
        var (api, h) = Make();
        h.Reply = _ => new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = StubHandler.Json("""{"resultDiv":1,"messageId":"A_S0001_I000001","message":"青木 一郎さん　出席","attendanceStatus":10,"touchedCount":32,"enrolledCount":40,"serverTime":"2026-11-16T08:55:03+09:00"}"""),
        };
        var r = await api.TouchAsync("TOKEN", "s1", "UID-1");
        Assert.Equal(1, r.ResultDiv);
        Assert.Equal(10, r.AttendanceStatus);
        Assert.Equal(32, r.TouchedCount);
        var (req, body) = h.Requests[0];
        Assert.Equal(HttpMethod.Post, req.Method);
        Assert.Equal("/api/v1/reception/touches", req.RequestUri!.AbsolutePath);
        Assert.Equal("TOKEN", req.Headers.GetValues("X-Reception-Token").Single());
        Assert.Contains("\"sessionId\":\"s1\"", body);
        Assert.Contains("\"cardUid\":\"UID-1\"", body);
    }

    [Fact]
    public async Task エラー応答は_状態と台帳のIDを持つ例外になる()
    {
        var (api, h) = Make();
        h.Reply = _ => new HttpResponseMessage(HttpStatusCode.Conflict) { Content = StubHandler.Json("""{"messageId":"A_S0001_E000004","message":"受付を開始できません"}""") };
        var e = await Assert.ThrowsAsync<ApiException>(() => api.StartAsync("s1"));
        Assert.Equal(409, e.Status);
        Assert.Equal("A_S0001_E000004", e.MessageId);
        h.Reply = _ => new HttpResponseMessage(HttpStatusCode.Unauthorized) { Content = StubHandler.Json("{}") };
        e = await Assert.ThrowsAsync<ApiException>(() => api.StopAsync("s1"));
        Assert.Equal(401, e.Status);
        Assert.Null(e.MessageId);
    }

    [Fact]
    public async Task 学生証の登録と_未登録の学生の取得()
    {
        var (api, h) = Make();
        h.Reply = r => r.Method == HttpMethod.Get
            ? new HttpResponseMessage(HttpStatusCode.OK) { Content = StubHandler.Json("""{"students":[{"studentId":"u1","studentCd":"2301","studentName":"学生A","email":"a@example.ac.jp","cardRegistered":false}]}""") }
            : new HttpResponseMessage(HttpStatusCode.Created);
        var list = await api.ListStudentsWithoutCardAsync();
        Assert.Equal("学生A", list.Single().StudentName);
        Assert.Equal("card=none", h.Requests[0].req.RequestUri!.Query.TrimStart('?'));
        await api.RegisterCardAsync("u1", "UID-9");
        Assert.Equal("/api/v1/students/u1/cards", h.Requests[1].req.RequestUri!.AbsolutePath);
        Assert.Contains("\"cardUid\":\"UID-9\"", h.Requests[1].body);
    }

    [Fact]
    public void カードIDは文字列表示にも出ない()
    {
        Assert.DoesNotContain("UID", CardEvent.Read("UID-SECRET").ToString());
    }
}
