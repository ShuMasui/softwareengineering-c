using System.Media;
using System.Net.Http;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Media;
using System.Windows.Threading;
using Reception.Core;

namespace Reception.App;

/// <summary>
/// 受付アプリの画面。結果の判定はしない（サーバが行う）。画面の状態は Reception.Core のコントローラが持つ。
/// 環境変数: RECEPTION_API_URL（既定 http://127.0.0.1:3000）、RECEPTION_DEV_USER（指定すると仮サインインを省く）、
/// RECEPTION_FAKE_READER=1（実機なしのデモ。画面から「かざす」を押せる）。
/// </summary>
public partial class MainWindow : Window
{
    sealed record DevUser(string Id, string Label);
    sealed record SessionItem(SessionInfo S)
    {
        public string Label => $"{S.SubjectName}　{S.StartDatetime.LocalDateTime:HH:mm}-{S.EndDatetime.LocalDateTime:HH:mm}　{S.RoomName}";
    }

    // 開発用の固定の教員（backend の internal/seed と同じ）。Cognito をつなぐ（B6）ときに消える。
    static readonly DevUser[] DevUsers =
    {
        new("00000000-0000-4000-8000-0000000000a1", "教員A（データベースの担当）"),
        new("00000000-0000-4000-8000-0000000000a2", "教員B（データベースの担当）"),
        new("00000000-0000-4000-8000-0000000000a3", "教員C（担当授業なし）"),
    };

    readonly string _apiUrl = Environment.GetEnvironmentVariable("RECEPTION_API_URL") ?? "http://127.0.0.1:3000";
    readonly bool _fake = Environment.GetEnvironmentVariable("RECEPTION_FAKE_READER") == "1";
    readonly DispatcherTimer _tick = new() { Interval = TimeSpan.FromSeconds(1) };
    ICardReader _reader = null!;
    ReceptionApi? _api;
    ReceptionController? _rc;
    RegistrationController? _reg;
    DateTimeOffset _resultUntil;
    DateTimeOffset _regResultUntil;
    bool _updatingList;

    public MainWindow()
    {
        InitializeComponent();
        DevUserBox.ItemsSource = DevUsers;
        _reader = _fake ? new FakeCardReader() : new PcscCardReader();
        _reader.CardPresented += ev => Dispatcher.InvokeAsync(() => OnCardAsync(ev));
        _tick.Tick += (_, _) => OnTick();
        _tick.Start();
        DemoPanel.Visibility = RegDemoPanel.Visibility = _fake ? Visibility.Visible : Visibility.Collapsed;
        Closed += (_, _) => { _tick.Stop(); _reader.Dispose(); };
        Loaded += async (_, _) =>
        {
            var preset = Environment.GetEnvironmentVariable("RECEPTION_DEV_USER");
            if (!string.IsNullOrEmpty(preset)) await SignInAsync(preset, preset);
            else SignInView.Visibility = Visibility.Visible;
        };
    }

    // ---- サインイン（仮） ----
    async void SignIn_Click(object sender, RoutedEventArgs e)
    {
        if (DevUserBox.SelectedItem is DevUser u) await SignInAsync(u.Id, u.Label);
    }

    async Task SignInAsync(string userId, string label)
    {
        _api = new ReceptionApi(new HttpClient { BaseAddress = new Uri(_apiUrl), Timeout = TimeSpan.FromSeconds(10) }, new DevAuth(userId));
        _rc = new ReceptionController(_api);
        _reg = new RegistrationController(_api);
        try
        {
            await _rc.LoadSessionsAsync(DateTimeOffset.Now);
        }
        catch (ApiException ex) when (ex.Status is 401 or 403)
        {
            SignInError.Text = ex.Status == 401 ? "サインインできませんでした" : Messages.Forbidden;
            SignInView.Visibility = Visibility.Visible;
            return;
        }
        catch (Exception ex) when (ex is HttpRequestException or TaskCanceledException)
        {
            SignInError.Text = Messages.CommunicationFailed;
            SignInView.Visibility = Visibility.Visible;
            return;
        }
        UserText.Text = DevUsers.FirstOrDefault(u => u.Id == userId)?.Label ?? label;
        SignInView.Visibility = Visibility.Collapsed;
        _reader.Start();
        RefreshReception();
    }

    // ---- 受付 ----
    void RefreshReception()
    {
        if (_rc == null) return;
        _updatingList = true;
        SessionBox.ItemsSource = _rc.Sessions.Select(s => new SessionItem(s)).ToList();
        SessionBox.SelectedItem = ((IEnumerable<SessionItem>)SessionBox.ItemsSource).FirstOrDefault(i => i.S.SessionId == _rc.Selected?.SessionId);
        _updatingList = false;
        RefreshState();
    }

    void RefreshState()
    {
        if (_rc == null) return;
        var receiving = _rc.State == ReceptionState.Receiving;
        ProgressText.Text = _rc.Selected == null ? "" : _rc.Progress;
        NoticeText.Text = _rc.Notice ?? (receiving ? "" : (_rc.State == ReceptionState.Closed ? "この授業回の受付は終了しています。" : Messages.NotReceiving));
        if (_resultUntil == default) ShowResult(null); // 表示中の結果がなければ、状態に合わせた案内にする
        StartStopButton.Content = receiving ? "受付終了" : "受付開始";
        StartStopButton.IsEnabled = _rc.Selected != null && _rc.State != ReceptionState.Closed;
        SessionBox.IsEnabled = ReloadButton.IsEnabled = !receiving;
        RegisterModeButton.IsEnabled = !receiving; // 受付中は登録モードに切り替えない
    }

    async void SessionBox_SelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        if (_updatingList || _rc == null || SessionBox.SelectedItem is not SessionItem item) return;
        _rc.Select(item.S);
        RefreshState();
        await Task.CompletedTask;
    }

    async void Reload_Click(object sender, RoutedEventArgs e)
    {
        if (_rc == null) return;
        try { await _rc.LoadSessionsAsync(DateTimeOffset.Now); RefreshReception(); }
        catch (Exception ex) when (ex is ApiException or HttpRequestException or TaskCanceledException) { NoticeText.Text = Messages.CommunicationFailed; }
    }

    async void StartStop_Click(object sender, RoutedEventArgs e)
    {
        if (_rc == null) return;
        StartStopButton.IsEnabled = false;
        try
        {
            if (_rc.State == ReceptionState.Receiving)
            {
                if (MessageBox.Show(this, "受付を終了します。申告のない学生は欠課（自動）になります。よろしいですか？", "受付終了", MessageBoxButton.OKCancel, MessageBoxImage.Question) != MessageBoxResult.OK) return;
                await _rc.StopAsync();
                ShowResult(null);
            }
            else
            {
                await _rc.StartAsync();
                ShowResult(null);
            }
        }
        catch (ApiException ex) { NoticeText.Text = ex.Status == 401 ? "サインインし直してください" : ex.Message; } // 409 は台帳のメッセージ（サーバの文言）
        catch (Exception ex) when (ex is HttpRequestException or TaskCanceledException) { NoticeText.Text = Messages.CommunicationFailed; }
        finally { RefreshState(); }
    }

    async Task OnCardAsync(CardEvent ev)
    {
        if (_rc == null) return;
        if (RegistrationView.Visibility == Visibility.Visible)
        {
            if (_reg == null) return;
            var o = await _reg.OnCardAsync(ev);
            if (o != null) { ShowReg(o); RefreshReg(); }
            return;
        }
        var d = await _rc.OnCardAsync(ev);
        if (d == null) return;
        ShowResult(d);
        RefreshState();
    }

    // ---- 表示 ----
    static Brush BrushOf(ResultColor c) => c switch
    {
        ResultColor.Green => new SolidColorBrush(Color.FromRgb(0x2E, 0x9E, 0x4F)),
        ResultColor.Yellow => new SolidColorBrush(Color.FromRgb(0xF2, 0xC1, 0x1B)),
        ResultColor.Blue => new SolidColorBrush(Color.FromRgb(0x2F, 0x6F, 0xDB)),
        ResultColor.Orange => new SolidColorBrush(Color.FromRgb(0xF0, 0x8A, 0x24)),
        _ => new SolidColorBrush(Color.FromRgb(0xD0, 0x3B, 0x3B)),
    };

    static void Beep(ResultSound s) { if (s == ResultSound.Success) SystemSounds.Asterisk.Play(); else SystemSounds.Hand.Play(); }

    void ShowResult(TouchDisplay? d)
    {
        if (d == null)
        {
            ResultPanel.Background = new SolidColorBrush(Color.FromRgb(0xF4, 0xF5, 0xF8));
            ResultText.Text = _rc?.State == ReceptionState.Receiving ? "学生証をかざしてください" : "";
            ResultText.Foreground = Brushes.Gray;
            return;
        }
        ResultPanel.Background = BrushOf(d.Color);
        ResultText.Text = d.Text; // カードIDは出さない
        ResultText.Foreground = d.Color == ResultColor.Yellow ? Brushes.Black : Brushes.White;
        _resultUntil = DateTimeOffset.Now + TouchDisplay.ShowFor;
        Beep(d.Sound);
    }

    void OnTick()
    {
        var now = DateTimeOffset.Now;
        ClockText.Text = now.ToString("yyyy/MM/dd HH:mm:ss");
        ReaderText.Text = _reader is PcscCardReader p ? p.Status : "デモ用リーダー";
        if (_rc != null) CountdownText.Text = _rc.CountdownText(now);
        if (_resultUntil != default && now >= _resultUntil) { _resultUntil = default; ShowResult(null); }
        if (_regResultUntil != default && now >= _regResultUntil) { _regResultUntil = default; ResetRegPanel(); }
    }

    // ---- 学生証登録モード ----
    async void RegisterMode_Click(object sender, RoutedEventArgs e)
    {
        if (_reg == null) return;
        try { await _reg.LoadAsync(); }
        catch (Exception ex) when (ex is ApiException or HttpRequestException or TaskCanceledException)
        {
            NoticeText.Text = Messages.CommunicationFailed;
            return;
        }
        ReceptionView.Visibility = Visibility.Collapsed;
        RegistrationView.Visibility = Visibility.Visible;
        ResetRegPanel();
        RefreshReg();
    }

    void RefreshReg()
    {
        if (_reg == null) return;
        RegProgress.Text = $"登録済み {_reg.Registered} / {_reg.Total}";
        RegCurrent.Text = _reg.Finished ? (_reg.Total == 0 ? "学生証が未登録の学生はいません" : Messages.AllRegistered) : $"{_reg.Current!.StudentCd}　{_reg.Current.StudentName}";
    }

    void ShowReg(RegistrationOutcome o)
    {
        RegPanel.Background = BrushOf(o.Color);
        RegResult.Text = o.Text;
        RegResult.Foreground = Brushes.White;
        _regResultUntil = DateTimeOffset.Now + TouchDisplay.ShowFor;
        Beep(o.Sound);
    }

    void ResetRegPanel()
    {
        RegPanel.Background = new SolidColorBrush(Color.FromRgb(0xF4, 0xF5, 0xF8));
        RegResult.Text = "新しい学生証をかざしてください";
        RegResult.Foreground = Brushes.Gray;
    }

    void RegSkip_Click(object sender, RoutedEventArgs e) { _reg?.Skip(); RefreshReg(); }

    void RegDone_Click(object sender, RoutedEventArgs e)
    {
        RegistrationView.Visibility = Visibility.Collapsed;
        ReceptionView.Visibility = Visibility.Visible;
        RefreshState();
    }

    // ---- デモ（実機なし）----
    void DemoTouch_Click(object sender, RoutedEventArgs e) => (_reader as FakeCardReader)?.Present(DemoUid.Text);
    void DemoFail_Click(object sender, RoutedEventArgs e) => (_reader as FakeCardReader)?.PresentFailure();
    void RegDemoTouch_Click(object sender, RoutedEventArgs e) => (_reader as FakeCardReader)?.Present(RegDemoUid.Text);
}
