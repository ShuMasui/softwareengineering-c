using System.Runtime.InteropServices;
using Reception.Core;

namespace Reception.App;

/// <summary>
/// PC/SC（winscard.dll）で学生証のIDを読む。PaSoRi RC-S300 の標準ドライバで、非接触カードの
/// 識別子を取る APDU（FF CA 00 00 00）を使う。FeliCa なら IDm、他の方式ならその UID が返る（未決 #5）。
/// 実機の確認はまだ（実機がないと試せない）。カードIDはログにも出さない。
/// </summary>
public sealed class PcscCardReader : ICardReader
{
    const uint ScopeUser = 0, ShareShared = 2, Protocols = 3 /* T0|T1 */, LeaveCard = 0;
    const int NoSmartcard = unchecked((int)0x8010000C), RemovedCard = unchecked((int)0x80100069);

    [DllImport("winscard.dll")] static extern int SCardEstablishContext(uint scope, IntPtr r1, IntPtr r2, out IntPtr ctx);
    [DllImport("winscard.dll")] static extern int SCardReleaseContext(IntPtr ctx);
    [DllImport("winscard.dll", CharSet = CharSet.Unicode)] static extern int SCardListReadersW(IntPtr ctx, string? groups, char[]? readers, ref int len);
    [DllImport("winscard.dll", CharSet = CharSet.Unicode)] static extern int SCardConnectW(IntPtr ctx, string reader, uint share, uint protocols, out IntPtr card, out uint active);
    [DllImport("winscard.dll")] static extern int SCardTransmit(IntPtr card, IntPtr pioSend, byte[] send, int sendLen, IntPtr pioRecv, byte[] recv, ref int recvLen);
    [DllImport("winscard.dll")] static extern int SCardDisconnect(IntPtr card, uint disposition);
    [DllImport("kernel32.dll", CharSet = CharSet.Unicode)] static extern IntPtr LoadLibraryW(string name);
    [DllImport("kernel32.dll")] static extern IntPtr GetProcAddress(IntPtr module, string name);

    public event Action<CardEvent>? CardPresented;
    public string Status { get; private set; } = "リーダー未接続";

    CancellationTokenSource? _cts;
    Task? _loop;

    public void Start()
    {
        if (_loop != null) return;
        _cts = new CancellationTokenSource();
        _loop = Task.Run(() => Poll(_cts.Token));
    }

    public void Stop()
    {
        _cts?.Cancel();
        try { _loop?.Wait(1000); } catch (AggregateException) { }
        _loop = null;
    }

    public void Dispose() => Stop();

    void Poll(CancellationToken ct)
    {
        var present = new HashSet<string>(); // いまカードが載っているリーダー（外すまで1回しか読まない）
        IntPtr ctx = IntPtr.Zero;
        try
        {
            while (!ct.IsCancellationRequested)
            {
                if (ctx == IntPtr.Zero && SCardEstablishContext(ScopeUser, IntPtr.Zero, IntPtr.Zero, out ctx) != 0) { ctx = IntPtr.Zero; Status = "リーダー未接続"; Wait(ct, 1000); continue; }
                var readers = ListReaders(ctx);
                if (readers.Count == 0) { Status = "リーダー未接続"; SCardReleaseContext(ctx); ctx = IntPtr.Zero; present.Clear(); Wait(ct, 1000); continue; }
                Status = "リーダー接続中";
                foreach (var r in readers) Check(ctx, r, present);
                Wait(ct, 300);
            }
        }
        finally { if (ctx != IntPtr.Zero) SCardReleaseContext(ctx); }
    }

    static void Wait(CancellationToken ct, int ms) => ct.WaitHandle.WaitOne(ms);

    static List<string> ListReaders(IntPtr ctx)
    {
        int len = 0;
        if (SCardListReadersW(ctx, null, null, ref len) != 0 || len <= 1) return new();
        var buf = new char[len];
        if (SCardListReadersW(ctx, null, buf, ref len) != 0) return new();
        return new string(buf).Split('\0', StringSplitOptions.RemoveEmptyEntries).ToList();
    }

    void Check(IntPtr ctx, string reader, HashSet<string> present)
    {
        var rc = SCardConnectW(ctx, reader, ShareShared, Protocols, out var card, out var active);
        if (rc == NoSmartcard || rc == RemovedCard) { present.Remove(reader); return; }
        if (rc != 0)
        {
            if (present.Add(reader)) CardPresented?.Invoke(CardEvent.Failure()); // 載っているが応答しない
            return;
        }
        try
        {
            if (!present.Add(reader)) return; // 同じカードを続けて読まない
            var uid = ReadUid(card, active);
            CardPresented?.Invoke(uid == null ? CardEvent.Failure() : CardEvent.Read(uid));
        }
        finally { SCardDisconnect(card, LeaveCard); }
    }

    static string? ReadUid(IntPtr card, uint protocol)
    {
        var lib = LoadLibraryW("winscard.dll");
        var pci = GetProcAddress(lib, protocol == 1 ? "g_rgSCardT0Pci" : "g_rgSCardT1Pci");
        byte[] cmd = { 0xFF, 0xCA, 0x00, 0x00, 0x00 };
        var recv = new byte[64];
        int len = recv.Length;
        if (SCardTransmit(card, pci, cmd, cmd.Length, IntPtr.Zero, recv, ref len) != 0) return null;
        if (len < 3 || recv[len - 2] != 0x90 || recv[len - 1] != 0x00) return null;
        return Convert.ToHexString(recv, 0, len - 2);
    }
}
