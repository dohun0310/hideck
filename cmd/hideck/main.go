package main

import (
	"context"
	"errors"
	"flag"
	"github.com/yibaiba/hideck/internal/mms"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/iniwex5/quectel-qmi-go/pkg/qmi"
	enginelogger "github.com/iniwex5/vowifi-go/engine/logger"
	"github.com/iniwex5/vowifi-go/runtimehost/carrier"
	"github.com/iniwex5/vowifi-go/runtimehost/voicehost"
	"github.com/yibaiba/hideck/internal/api"
	"github.com/yibaiba/hideck/internal/audiotranscode"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/device"
	"github.com/yibaiba/hideck/internal/mbn"
	"github.com/yibaiba/hideck/internal/netprobe"
	"github.com/yibaiba/hideck/internal/notify"
	"github.com/yibaiba/hideck/internal/openwrt"
	"github.com/yibaiba/hideck/internal/outbound"
	"github.com/yibaiba/hideck/internal/phone"
	proxyserver "github.com/yibaiba/hideck/internal/proxy/server"
	"github.com/yibaiba/hideck/internal/proxy/traffic"
	"github.com/yibaiba/hideck/internal/simcall"
	"github.com/yibaiba/hideck/internal/tgcall"
	"github.com/yibaiba/hideck/internal/upstreamproxy"
	"github.com/yibaiba/hideck/internal/volte"
	"github.com/yibaiba/hideck/internal/webdavarchive"
	"go.uber.org/zap"

	"github.com/yibaiba/hideck/internal/web"
	"github.com/yibaiba/hideck/pkg/logger"
)

func main() {
	const voiceRecordingDirectory = "data/recordings/voice"
	// Parse flags
	var configPath string
	var backendOnly bool
	flag.StringVar(&configPath, "c", "config/config.yaml", "config file path")
	flag.BoolVar(&backendOnly, "backend-only", false, "run as backend-only (disable embedded web UI)")
	flag.Parse()

	// 1. 加载配置
	created, _, err := config.EnsureDefaultFile(configPath)
	if err != nil {
		log.Fatalf("failed to initialize config manager: %v", err)
	}
	if created {
		log.Printf("created %s; find the initial admin password in that file", configPath)
	}
	if err := config.InitGlobalManager(configPath); err != nil {
		log.Fatalf("failed to initialize config manager: %v", err)
	}
	cfg := config.GetConfig()

	// 2. 初始化日志
	logger.Setup(logger.LogConfig{
		Debug:    cfg.Server.Debug,
		Filename: "logs/app.log",
	})
	// 将内置 slog 重定向到已就绪的系统日志框架
	slog.SetDefault(slog.New(logger.NewSlogHandler(logger.ZapLogger())))
	// The SWu/IKE engine logs to stderr on its own, so its lines never reached
	// logs/app.log. Route it through the same console, file and SSE outputs.
	// pkg/logger adds one caller skip for its own wrappers and the engine
	// wrappers add theirs, so take one back to report the real caller.
	enginelogger.Set(logger.ZapLogger().WithOptions(zap.AddCallerSkip(-1)))
	logger.Info("HiDeck modem manager starting...")

	go func() {
		disclaimer := `
======================================================================
[HiDeck Disclaimer and Terms of Use]
1. This software is for personal technical testing and research only. Any commercial use is strictly prohibited.
2. Using this software for any illegal or non-compliant purpose is strictly prohibited.
3. This software performs low-level communication operations. You bear all hardware, billing and network risks arising from testing.
4. The author is not liable for any direct or indirect loss caused by using this software.
======================================================================`
		logger.Warn(disclaimer)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			logger.Warn(disclaimer)
		}
	}()

	loadResult, err := carrier.LoadCarrierOverridesResult("")
	if err != nil {
		carrier.ClearCarrierOverrides()
		logger.Warn("failed to load carrier_overrides; falling back to built-in carrier config",
			"path", loadResult.Path,
			"err", err)
	} else if loadResult.Missing {
		//logger.Info("carrier_overrides 文件不存在，使用内置运营商配置", "path", loadResult.Path)
	} else {
		logger.Info("carrier_overrides loaded", "path", loadResult.Path, "entries", loadResult.Count)
	}

	// 3. 初始化数据库
	dbPath := "data/hideck.db"
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		log.Fatalf("failed to create database directory: %v", err)
	}
	if err := db.Init(dbPath); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	dbResolvedPath := dbPath
	if absPath, err := filepath.Abs(dbPath); err == nil {
		dbResolvedPath = absPath
	}
	logger.Info("database initialized", "path", dbPath, "resolved_path", dbResolvedPath)
	countryResult := upstreamproxy.InitCountryTable(context.Background(), upstreamproxy.CountryTableOptions{
		CachePath: upstreamproxy.DefaultCountryTableCachePath,
	})
	if countryResult.Err != nil {
		logger.Warn("MCC/MNC country table unavailable; VoWiFi country proxy rules will treat the country as unknown and connect directly",
			"path", countryResult.CachePath,
			"source_url", countryResult.SourceURL,
			"source", countryResult.Source,
			"err", countryResult.Err)
	} else {
		logger.Info("MCC/MNC country table loaded",
			"path", countryResult.CachePath,
			"source", countryResult.Source,
			"rows", countryResult.RowCount,
			"countries", countryResult.Countries)
	}
	go func() {
		need, err := db.NeedBackfillSMSContacts()
		if err != nil {
			logger.Error("SMS contact backfill check failed", "err", err)
			return
		}
		if !need {
			return
		}
		logger.Info("starting SMS contact backfill")
		if err := db.BackfillSMSPeerAndContacts(1000); err != nil {
			logger.Error("SMS contact backfill failed", "err", err)
			return
		}
		logger.Info("SMS contact backfill completed")
	}()

	// 4. 初始化设备池

	dynamicInterfaceMapper := openwrt.NewMapper(cfg.System.OpenWRTDynamicInterfaces)
	pool := device.NewPoolWithDynamicInterfaceMapper(cfg, dynamicInterfaceMapper)
	mbnService := mbn.New(mbn.Options{Context: pool.Context(), Store: mbn.NewDatabaseStore(db.DB), Files: mbn.DiskFiles{Directory: "data/mbn"}, Gateway: device.MBNGateway{Pool: pool, Probe: func(ctx context.Context, iface, target string) error {
		return netprobe.New(netprobe.Config{Interface: iface, Timeout: 15 * time.Second}).Check(ctx, target)
	}}})
	if err := mbnService.Recover(pool.Context()); err != nil {
		log.Fatalf("failed to recover MBN operation records: %v", err)
	}
	pool.SetMBNService(mbnService)
	outboundLimiter, err := outbound.New(db.NewOutboundUsageStore(db.DB), cfg.OutboundLimits, time.Now)
	if err != nil {
		log.Fatalf("failed to initialize outbound rate limits: %v", err)
	}
	pool.SetOutboundLimiter(outboundLimiter)
	if cfg.Server.SMSRateLimitDisabled {
		logger.Warn("server.sms_rate_limit_disabled is deprecated; SMS and outgoing calls now use the outbound_limits config")
	}

	pool.SetPolicyResolver(db.CardPolicyResolver{})

	// 6. 初始化代理实例管理器
	proxyMgr := proxyserver.NewManager()
	logger.Info("proxy instance manager initialized")

	// 7. 初始化语音网关
	// voiceGW 始终创建，用于管理 VoWiFi Agent（SimulateCall 等）。
	var notifyMgr *notify.Manager
	audioTranscoder := audiotranscode.New()
	voiceGW := voicehost.NewGateway()
	voiceGW.SetPCAPDirectory(voiceRecordingDirectory)
	voiceGW.SetAudioTranscoder(audioTranscoder)
	pool.SetVoiceGateway(voiceGW)
	notificationStateStore := notify.NewFileRuntimeStateStore(
		filepath.Join(filepath.Dir(configPath), "notification-state.json"),
	)
	notificationManagerOptions := notify.ManagerOptions{
		StateStore: notificationStateStore, DeferCommandReceiverStart: true,
	}

	if err := voiceGW.Start(context.Background()); err != nil {
		logger.Error("voice gateway failed to start", "err", err)
	} else {
		logger.Info("voice gateway started")

		// 通知管理器初始化
		var err error
		notifyMgr, err = notify.NewManagerWithOptions(cfg, pool, notificationManagerOptions)
		if err != nil {
			logger.Warn("notification manager initialization error", "err", err)
		} else {
			pool.SetNotifier(notifyMgr)
			voiceGW.SetNotifier(notifyMgr)
		}

	}

	// 5. 启动工作器 (代理, 短信, 健康检查)
	_ = pool.StartAll()

	trafficSampler := traffic.New(traffic.Options{Pool: pool, Mgr: proxyMgr})
	trafficSampler.Start()
	realtimeTraffic := traffic.NewRealtimeManager(traffic.RealtimeOptions{Pool: pool})

	// 7. 启动 API 服务器
	// 准备静态文件系统
	var staticFS http.FileSystem
	if backendOnly {
		logger.Info("backend-only mode enabled (frontend static assets not mounted)")
	} else {
		distFS, err := web.GetFS()
		if err != nil {
			log.Fatalf("failed to load embedded web files: %v", err)
		}
		staticFS = http.FS(distFS)
	}

	// 通知管理器如果在上方未初始化，在这里兜底（防止 VoiceGW 未配置/启动的场景）
	if notifyMgr == nil {
		var err error
		notifyMgr, err = notify.NewManagerWithOptions(cfg, pool, notificationManagerOptions)
		if err != nil {
			logger.Warn("notification manager initialization error", "err", err)
		} else {
			pool.SetNotifier(notifyMgr)
			if voiceGW != nil {
				voiceGW.SetNotifier(notifyMgr)
			}
		}
	}
	var callResultNotifier phone.ResultNotifier
	if notifyMgr != nil {
		callResultNotifier = notifyMgr
	}
	phoneGateway := &volte.Mux{
		BeforeDial: pool.AuthorizeOutboundCall,
		IMS:        voiceGW,
		Native:     pool.NativeVoLTEController(),
		IsNative:   pool.IsNativeVoLTE,
		Modem:      pool.ModemVoiceController(),
		IsModem:    pool.IsModemVoice,
	}
	// 模拟来电网关包在真实语音网关外面：以 sim- 开头的通话由它自己处理，
	// 其余原样交给真实网关。没有基带模块时也能演练来电流程；默认关闭，
	// 在 Telegram 通话设置里打开“模拟通话”后才可使用。
	simulatedCalls := simcall.New(phoneGateway)
	simulatedCalls.SetEnabled(cfg.TelegramCall.SimulationEnabled)
	phoneService, err := phone.NewService(phone.ServiceOptions{
		Gateway: simulatedCalls, Store: db.NewVoiceCallStore(db.DB), Transcoder: audioTranscoder,
		PromptDecoder: audioTranscoder,
		Notifier:      callResultNotifier, RecordingDir: voiceRecordingDirectory,
		WebRTCUDPAddress: cfg.Server.WebRTCUDPAddress, WebRTCPublicHost: cfg.Server.WebRTCPublicHost,
		ICEServers:     cfg.Server.ICEServers,
		RealtimeCodecs: availableRealtimeCodecs(audioTranscoder),
		NewRealtimeCodec: func(codec, fmtp string) (phone.RealtimeCodec, error) {
			return audioTranscoder.NewRealtimeCodec(codec, fmtp)
		},
		ResolveICCID: pool.CurrentICCIDForDevice,
		AutoAnswer: phone.AutoAnswerConfig{
			AudioPath: cfg.System.AutoAnswer.AudioFile,
			Devices:   phoneAutoAnswerDevices(cfg.System.AutoAnswer.Devices),
		},
	})
	if err != nil {
		log.Fatalf("failed to initialize phone media service: %v", err)
	}

	apiServer := api.New(cfg, pool, staticFS, proxyMgr, voiceGW, notifyMgr, configPath)
	archiveManager, err := webdavarchive.NewManager(webdavarchive.ManagerOptions{
		Store: webdavarchive.NewDatabaseStore(db.DB), RecordingDir: voiceRecordingDirectory,
		Config: archiveRuntimeConfig(cfg.Archive),
	})
	if err != nil {
		log.Fatalf("failed to initialize WebDAV archive service: %v", err)
	}
	archiveManager.Start(context.Background())
	apiServer.SetArchiveManager(archiveManager)
	if notifyMgr != nil {
		notifyMgr.StartCommandReceivers()
	}
	apiServer.SetVoiceRecordingDirectory(voiceRecordingDirectory)
	apiServer.SetMMSService(mms.NewService("data/mms"))
	apiServer.SetPhoneService(phoneService)
	apiServer.SetSimulatedCalls(simulatedCalls)
	telegramCall, err := tgcall.NewService(tgcall.ServiceOptions{
		Phone: phoneService, DeviceLabel: pool.WorkerName,
		// 与网页拨号相同的拨前准备；模拟设备不在设备池里，无需准备。
		PrepareDial: func(ctx context.Context, deviceID string) error {
			if deviceID == simcall.DefaultDeviceID {
				return nil
			}
			return pool.PrepareCellularCall(ctx, deviceID)
		},
		Config: api.TelegramCallRuntimeConfig(cfg.TelegramCall),
	})
	if err != nil {
		logger.Error("failed to initialize Telegram call forwarding", "err", err)
	} else {
		apiServer.SetTelegramCall(telegramCall)
	}
	apiServer.SetRealtimeTraffic(realtimeTraffic)

	syncProxyConfigs := func(reason, deviceID string) {
		if err := apiServer.SyncProxyConfigs(); err != nil {
			logger.Warn("failed to sync proxy config", "reason", reason, "device_id", deviceID, "err", err)
			return
		}
		logger.Debug("proxy config synced", "reason", reason, "device_id", deviceID)
	}
	pool.OnDataConnected(func(deviceID string) {
		syncProxyConfigs("qmi_data_connected", deviceID)
	})

	// 启动后同步代理配置到实例管理器
	go func() {
		time.Sleep(500 * time.Millisecond) // 等待 API 服务器初始化
		syncProxyConfigs("startup", "")
	}()

	apiErrCh := make(chan error, 1)
	go func() {
		if err := apiServer.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			apiErrCh <- err
		}
	}()

	logger.Info("all services started")

	quit := make(chan os.Signal, 2)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	// 8. 等待关闭信号
	var sig os.Signal
	select {
	case sig = <-quit:
		logger.Info("shutdown signal received", "signal", sig.String())
	case err := <-apiErrCh:
		logger.Error("API server failed", "err", err)
	}
	logger.Info("gracefully shutting down all services...")

	// 9. 优雅关闭
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer shutdownCancel()

	done := make(chan struct{})
	go func() {
		if err := apiServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("error shutting down API server", "err", err)
		}
		simulatedCalls.Close()

		if notifyMgr != nil {
			notifyMgr.Close()
		}

		trafficSampler.Stop()

		if err := proxyMgr.Shutdown(shutdownCtx); err != nil {
			logger.Error("error shutting down proxy instances", "err", err)
		}

		// 关闭语音网关
		if voiceGW != nil {
			if err := voiceGW.Stop(); err != nil {
				logger.Error("error shutting down voice gateway", "err", err)
			}
		}

		if err := pool.ShutdownContext(shutdownCtx); err != nil {
			logger.Error("error shutting down worker pool", "err", err)
		}
		qmi.StopStartedProxy()
		close(done)
	}()

	select {
	case <-done:
	case <-quit:
	case <-time.After(20 * time.Second):
		logger.Warn("shutdown timed out; forcing exit")
	}

	logger.Info("Goodbye!")
}

func archiveRuntimeConfig(value config.ArchiveConfig) webdavarchive.RuntimeConfig {
	return webdavarchive.RuntimeConfig{
		Enabled: value.Enabled, Endpoint: value.Endpoint, Username: value.Username,
		Password: value.Password, BasePath: value.BasePath,
		Interval: time.Duration(value.IntervalHours) * time.Hour, RetentionDays: value.RetentionDays,
		AutoCleanup: value.AutoCleanup, IncludeSMS: value.IncludeSMS,
		IncludeCalls: value.IncludeCalls, IncludeRecordings: value.IncludeRecordings,
	}
}

func phoneAutoAnswerDevices(devices map[string]config.AutoAnswerDeviceConfig) map[string]phone.AutoAnswerDeviceConfig {
	result := make(map[string]phone.AutoAnswerDeviceConfig, len(devices))
	for deviceID, deviceConfig := range devices {
		result[deviceID] = phone.AutoAnswerDeviceConfig{
			Enabled: deviceConfig.Enabled, Delay: time.Duration(deviceConfig.DelaySeconds) * time.Second,
		}
	}
	return result
}

func availableRealtimeCodecs(transcoder *audiotranscode.Transcoder) []string {
	available := make([]string, 0, 2)
	for _, codec := range []string{"AMR-WB", "AMR", "EVS"} {
		if err := transcoder.ValidateRealtimeCodec(codec); err != nil {
			logger.Warn("real-time voice codec unavailable", "codec", codec, "err", err)
			continue
		}
		available = append(available, codec)
	}
	return available
}
