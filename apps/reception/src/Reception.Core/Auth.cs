using System.Net.Http;

namespace Reception.Core;

/// <summary>認証のヘッダを付ける。認証の処理は1か所に隔離し、Cognito は最後につなぐ（ENG-005、WIN の仮の決め）。</summary>
public interface IAuthHeaderProvider
{
    void Apply(HttpRequestMessage request);
}

/// <summary>開発用（AUTH_MODE=dev のサーバだけ受け付ける）。user_id を X-Dev-User で送る。</summary>
public sealed class DevAuth : IAuthHeaderProvider
{
    public const string Header = "X-Dev-User";
    public string UserId { get; }
    public DevAuth(string userId) { UserId = userId; }
    public void Apply(HttpRequestMessage request) => request.Headers.TryAddWithoutValidation(Header, UserId);
}
