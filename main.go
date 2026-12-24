package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/KorboCoder/lazytoggl/internal/config"
	"github.com/KorboCoder/lazytoggl/internal/toggl"
	"github.com/KorboCoder/lazytoggl/internal/ui"
	"github.com/KorboCoder/lazytoggl/internal/ui/onboard"
)

// XTWINOPS 22 / 23: push and pop the window title.
const (
	pushTitle = "\x1b[22;0t"
	popTitle  = "\x1b[23;0t"
)

func main() {
	useMock := flag.Bool("mock", false, "run against in-memory mock data instead of the real Toggl API")
	flag.Parse()

	var svc toggl.Service
	if *useMock {
		svc = toggl.NewMock()
	} else {
		client, err := setupClient()
		if err != nil {
			fmt.Fprintln(os.Stderr, "lazytoggl:", err)
			os.Exit(1)
		}
		if client == nil {
			return // onboarding was cancelled
		}
		svc = client
	}

	// The app sets the window title (see ui.windowTitle). Save the
	// terminal's own on its title stack and put it back after: Bubble Tea
	// doesn't, and terminals without a stack ignore both.
	fmt.Print(pushTitle)
	p := tea.NewProgram(ui.New(svc), tea.WithAltScreen(), tea.WithMouseCellMotion())
	final, err := p.Run()
	fmt.Print(popTitle)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lazytoggl:", err)
		os.Exit(1)
	}
	// Deletes that didn't reach Toggl on the way out, now that the screen
	// is back.
	if m, ok := final.(ui.Model); ok && m.QuitError() != "" {
		fmt.Fprintln(os.Stderr, "lazytoggl:", m.QuitError())
		os.Exit(1)
	}
}

// setupClient gets a working, workspace-scoped toggl.Client: onboarding on
// first run, otherwise the cached token and workspace id (see
// docs/ARCHITECTURE.md — this is what lets normal launches skip /me). A nil
// client with a nil error means the user cancelled onboarding.
func setupClient() (*toggl.Client, error) {
	token, err := config.LoadToken()
	if errors.Is(err, config.ErrNoKeychain) {
		fmt.Fprintf(os.Stderr, "lazytoggl: %v.\nThe token you enter won't be saved. Set $%s to skip this step next time.\n\n", err, config.EnvToken)
	} else if err != nil {
		return nil, fmt.Errorf("reading saved token: %w", err)
	}

	if token == "" {
		token, me, cancelled, err := runOnboarding()
		if err != nil {
			return nil, err
		}
		if cancelled {
			return nil, nil
		}
		// Without a keychain the token lives only in this run's memory;
		// the warning above already said so.
		_ = config.SaveToken(token)
		if err := config.Save(config.Config{WorkspaceID: me.DefaultWorkspaceID}); err != nil {
			return nil, fmt.Errorf("saving config: %w", err)
		}
		client := toggl.NewClient(token)
		client.SetWorkspaceID(me.DefaultWorkspaceID)
		return client, nil
	}

	client := toggl.NewClient(token)
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("reading cached config: %w", err)
	}
	if cfg.WorkspaceID != 0 {
		client.SetWorkspaceID(cfg.WorkspaceID)
		return client, nil
	}

	// A token exists (e.g. via $TOGGL_API_TOKEN) but we've never cached its
	// workspace id — one-time /me call to discover and cache it.
	me, err := client.Me(context.Background())
	if err != nil {
		return nil, fmt.Errorf("validating token: %w", err)
	}
	if err := config.Save(config.Config{WorkspaceID: me.DefaultWorkspaceID}); err != nil {
		return nil, fmt.Errorf("saving config: %w", err)
	}
	return client, nil
}

func runOnboarding() (token string, me toggl.Me, cancelled bool, err error) {
	validate := func(ctx context.Context, token string) (toggl.Me, error) {
		return toggl.NewClient(token).Me(ctx)
	}
	p := tea.NewProgram(onboard.New(validate))
	finalModel, err := p.Run()
	if err != nil {
		return "", toggl.Me{}, false, fmt.Errorf("running onboarding: %w", err)
	}
	m := finalModel.(onboard.Model)
	if m.Cancelled {
		return "", toggl.Me{}, true, nil
	}
	return m.Token, m.Me, false, nil
}
