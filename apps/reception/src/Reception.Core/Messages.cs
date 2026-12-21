namespace Reception.Core;

/// <summary>
/// 受付アプリが自分で出す文言。台帳（docs/engineering/catalog/messages.md）にあるものは ID で参照する。
/// 判定結果の文言はサーバが返す（messageId / message）ので、ここには置かない。
/// </summary>
public static class Messages
{
    // 台帳のメッセージ
    public const string ReadFailedId = "A_S0001_W000001";
    public const string ReadFailed = "読み取れませんでした。もう一度かざしてください";
    public const string CardTakenId = "A_S0005_E000001";
    public const string CardTaken = "この学生証は別の学生に登録済みです";
    public const string ForbiddenId = "SYSCOMMON_E000101";
    public const string Forbidden = "この画面を表示する権限がありません";

    // 台帳にない、画面上の案内（モック docs/windows/mocks に合わせた仮の文言）
    public const string CommunicationFailed = "通信に失敗しました。時間をおいて、もう一度お試しください";
    public const string NotReceiving = "受付開始前は、かざしても読み取りません。";
    public const string NoSessions = "今の時刻に受付できる授業回がありません";
    public static string CardRegistered(string name) => $"{name}さん　学生証を登録しました";
    public const string AllRegistered = "すべての学生の登録が終わりました";
    public static string Stopped(int autoAbsent) => $"受付を終了しました。{autoAbsent}名を欠課（自動）で登録しました。";
}
