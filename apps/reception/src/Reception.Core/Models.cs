namespace Reception.Core;

/// <summary>今の時刻に合う担当授業回（api.yml の TodaySession）。</summary>
public sealed record SessionInfo(
    string SessionId, string ClassId, string SubjectName, string RoomName,
    DateTimeOffset StartDatetime, DateTimeOffset EndDatetime,
    int SessionDiv, int ReceptionStatus, int TouchedCount, int EnrolledCount, bool NotConducted);

public sealed record SessionList(DateTimeOffset ServerTime, IReadOnlyList<SessionInfo> Sessions);

public sealed record StartResult(string SessionId, string ReceptionToken, DateTimeOffset ServerTime);

public sealed record StopResult(int TouchedCount, int EnrolledCount, int AutoAbsentCount);

/// <summary>申告の結果。ResultDiv は 1 受付／2 申告済み／7 受講対象外／8 未登録／9 締切後。</summary>
public sealed record TouchResult(
    int ResultDiv, string MessageId, string Message, int? AttendanceStatus,
    int TouchedCount, int EnrolledCount, DateTimeOffset ServerTime);

/// <summary>学生。カードIDは持たない（画面に出さない）。</summary>
public sealed record StudentInfo(string StudentId, string StudentCd, string StudentName, string Email, bool CardRegistered);

/// <summary>サーバが返したエラー。MessageId は台帳のID（401 にはない）。</summary>
public sealed class ApiException : Exception
{
    public int Status { get; }
    public string? MessageId { get; }
    public ApiException(int status, string? messageId, string? message)
        : base(message ?? $"HTTP {status}") { Status = status; MessageId = messageId; }
}
