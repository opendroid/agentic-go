package gensers

import (
	"context"
	"os"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
)

// Module provides the dependencies for the application.
var Module = fx.Module("agentic-go",
	fx.Provide(
		NewContext,
		NewModel,
		NewAgent,
		NewConfig,
		NewLauncher,
		NewGensersService,
	),
	fx.Invoke(RegisterHooks),
)

// Launcher is an interface for the application launcher.
type Launcher interface {
	Execute(ctx context.Context, config *adk.Config, args []string) error
	CommandLineSyntax() string
}

// NewContext provides a background context.
func NewContext() context.Context {
	return context.Background()
}

// NewModel provides a Gemini model.
func NewModel(ctx context.Context) (model.LLM, error) {
	return gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
}

// NewAgent provides the LLM agent.
func NewAgent(model model.LLM) (agent.Agent, error) {
	return llmagent.New(llmagent.Config{
		Name:        "hello_time_agent",
		Model:       model,
		Description: "Tells the current time in a specified city.",
		Instruction: "You are a helpful assistant that tells the current time in a city.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
}

// NewConfig provides the ADK configuration.
func NewConfig(agent agent.Agent) *adk.Config {
	return &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(agent),
	}
}

// NewLauncher provides the full launcher.
func NewLauncher() Launcher {
	return full.NewLauncher()
}

// GensersService encapsulates the main application execution.
type GensersService struct {
	logger   *zap.Logger
	launcher Launcher
	config   *adk.Config
	ctx      context.Context
}

// NewGensersService creates a new GensersService.
func NewGensersService(logger *zap.Logger, l Launcher, config *adk.Config, ctx context.Context) *GensersService {
	return &GensersService{
		logger:   logger,
		launcher: l,
		config:   config,
		ctx:      ctx,
	}
}

// RegisterHooks registers Fx lifecycle hooks for the GensersService.
func RegisterHooks(lc fx.Lifecycle, s *GensersService) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			s.logger.Info("Starting GensersService")
			go func() {
				if err := s.launcher.Execute(s.ctx, s.config, os.Args[1:]); err != nil {
					s.logger.Error("Launcher failed", zap.Error(err))
					panic(err)
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			s.logger.Info("Stopping GensersService")
			return nil
		},
	})
}
