package neurocall

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"go-mongo-vue-extention-go/NeuroCallAi/core"
	"go-mongo-vue-extention-go/NeuroCallAi/pkg/llm"
	"go-mongo-vue-extention-go/NeuroCallAi/pkg/stt"
	"go-mongo-vue-extention-go/NeuroCallAi/pkg/tts"
)

var (
	ErrMissingSTTModelPath = errors.New("neurocall: STT model path is required")
	ErrMissingExternalIP   = errors.New("neurocall: external IP is required")
	ErrAlreadyStarted      = errors.New("neurocall: runtime is already started")
	ErrRuntimeClosed       = errors.New("neurocall: runtime is closed")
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
	mu        sync.Mutex
	stopOnce  sync.Once
	server    *core.SIPServer
	tts       *tts.LocalTTS
	started   bool
	starting  bool
	closed    bool
	startDone chan struct{}
	stopCh    chan struct{}
	stopErr   error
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
		tts:    localTTS,
		stopCh: make(chan struct{}),
	}, nil
}
func (r *Runtime) Start(ctx context.Context) error {
	if ctx == nil {
		return errors.New("neurocall: context is nil")
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return ErrRuntimeClosed
	}
	if r.started || r.starting {
		r.mu.Unlock()
		return ErrAlreadyStarted
	}
	r.starting = true
	r.startDone = make(chan struct{})
	startDone := r.startDone
	r.mu.Unlock()
	// Listen must run outside the Runtime mutex.
	err := r.server.Listen(ctx)
	r.mu.Lock()
	r.starting = false
	if err == nil && !r.closed {
		r.started = true
	}
	closed := r.closed
	close(startDone)
	r.mu.Unlock()
	if err != nil {
		stopErr := r.Stop()
		startErr := fmt.Errorf("start SIP server: %w", err)
		if stopErr != nil {
			return errors.Join(startErr, stopErr)
		}
		return startErr
	}
	if closed {
		return ErrRuntimeClosed
	}
	go func() {
		select {
		case <-ctx.Done():
			_ = r.Stop()
		case <-r.stopCh:
		}
	}()
	return nil
}

func (r *Runtime) Stop() error {
	r.stopOnce.Do(func() {
		r.mu.Lock()

		r.closed = true
		r.started = false

		var startDone chan struct{}

		if r.starting {
			startDone = r.startDone
		}

		r.mu.Unlock()

		// Wait until an ongoing Listen operation finishes.
		if startDone != nil {
			<-startDone
		}

		close(r.stopCh)

		if err := r.server.Stop(); err != nil {
			r.stopErr = errors.Join(
				r.stopErr,
				fmt.Errorf("stop SIP server: %w", err),
			)
		}

		if err := r.tts.Close(); err != nil {
			r.stopErr = errors.Join(
				r.stopErr,
				fmt.Errorf("close TTS: %w", err),
			)
		}
	})

	return r.stopErr
}
