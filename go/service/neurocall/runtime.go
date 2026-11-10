package neurocall

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/daniyelford/NeuroCallAi/core"
	"github.com/daniyelford/NeuroCallAi/pkg/llm"
	"github.com/daniyelford/NeuroCallAi/pkg/stt"
	"github.com/daniyelford/NeuroCallAi/pkg/tts"
)

var (
	ErrMissingSTTModelPath = errors.New("neurocall: STT model path is required")
	ErrMissingExternalIP   = errors.New("neurocall: external IP is required")
	ErrAlreadyStarted      = errors.New("neurocall: runtime is already started")
)

type Config struct {
	STTModelPath string
	ExternalIP   string
	Domain       string
	SIPPort      int
	RTPMinPort   int
	RTPMaxPort   int
}

type Runtime struct {
	mu      sync.Mutex
	server  *core.SIPServer
	started bool
}

func New(cfg Config) (*Runtime, error) {
	if cfg.STTModelPath == "" {
		return nil, ErrMissingSTTModelPath
	}

	if cfg.ExternalIP == "" {
		return nil, ErrMissingExternalIP
	}

	coreCfg := core.DefaultConfig()

	coreCfg.SIP.ExternalIP = cfg.ExternalIP
	coreCfg.SIP.Domain = cfg.Domain

	if cfg.SIPPort > 0 {
		coreCfg.SIP.SIPPort = cfg.SIPPort
	}

	if cfg.RTPMinPort > 0 {
		coreCfg.SIP.RTPMinPort = cfg.RTPMinPort
	}

	if cfg.RTPMaxPort > 0 {
		coreCfg.SIP.RTPMaxPort = cfg.RTPMaxPort
	}

	if coreCfg.SIP.RTPMinPort > coreCfg.SIP.RTPMaxPort {
		return nil, fmt.Errorf("neurocall: invalid RTP port range")
	}

	model, err := stt.LoadSTTModel(cfg.STTModelPath)
	if err != nil {
		return nil, fmt.Errorf("load STT model: %w", err)
	}

	localSTT, err := stt.NewLocalSTT(
		model,
		stt.DefaultFeatureConfig(),
	)
	if err != nil {
		return nil, fmt.Errorf("create local STT: %w", err)
	}

	localSTT.DecodeMode = stt.DecodeModeBeam
	localSTT.BeamWidth = 10

	localLLM := llm.NewLocalLLM()
	localTTS, err := tts.NewLocalTTS()
	if err != nil {
		return nil, fmt.Errorf("create local TTS: %w", err)
	}
	server := core.NewSIPServer(
		coreCfg.SIP,
		nil,
		nil,
		localSTT,
		localLLM,
		localTTS,
	)

	return &Runtime{
		server: server,
	}, nil
}

func (r *Runtime) Start(ctx context.Context) error {
	r.mu.Lock()

	if r.started {
		r.mu.Unlock()
		return ErrAlreadyStarted
	}

	r.started = true
	r.mu.Unlock()

	if err := r.server.Listen(ctx); err != nil {
		r.mu.Lock()
		r.started = false
		r.mu.Unlock()

		return fmt.Errorf("start SIP server: %w", err)
	}
	// go func() {
	// 	<-ctx.Done()

	// 	r.mu.Lock()
	// 	r.started = false
	// 	r.mu.Unlock()
	// }()
	return nil
}

func (r *Runtime) Stop() error {
	r.mu.Lock()

	if !r.started {
		r.mu.Unlock()
		return nil
	}

	r.started = false
	r.mu.Unlock()

	if err := r.server.Stop(); err != nil {
		return fmt.Errorf("stop SIP server: %w", err)
	}

	return nil
}
