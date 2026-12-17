// Package slash contains a wrapper for the Discord client to handle slash
// command request-response interactions.
package slash

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Request contains the Discord API session and contents of the slash command
// requested.
type Request struct {
	// Session is the Discord API session itself for further requests.
	Session *discordgo.Session

	// User is the Discord user who made the request.
	User *discordgo.User

	// Command  is the configuration of the slash command requested.
	Command *discordgo.ApplicationCommandInteractionData

	// Interaction is the complete interaction received.
	Interaction *discordgo.Interaction
}

// HandlerFunc is a function invoked by [Server] in response to receiving a
// slash command that has been registered with it.
type HandlerFunc func(context.Context, *Request) (*discordgo.InteractionResponse, error)

// Server is a wrapper for the Discord client to handle slash command
// request-response interactions.
type Server struct {
	// Timeout optionally configures a timeout on the context passed to each
	// slash command.
	Timeout time.Duration

	base  context.Context
	appID string

	// discord api web socket.
	ws *discordgo.Session

	// registered handlers.
	hn map[string]HandlerFunc
	mu sync.RWMutex

	// optional logger.
	log *slog.Logger
}

// New initializes a new server for handling single invocations of Discord
// slash commands received from Discord API, authenticating with the the given
// appID and token.
//
// The base context will be passed to each [HandlerFunc] invocation.
//
// If not nil, unhandled errors will be logged to the given logger.
func New(base context.Context, log *slog.Logger, appID, token string) (*Server, error) {
	if base == nil {
		base = context.Background()
	}

	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	ws, err := discordgo.New(token)
	if err != nil {
		return nil, fmt.Errorf("could not create discord API session: %w", err)
	}

	srv := &Server{
		base:  base,
		appID: appID,
		ws:    ws,
		hn:    make(map[string]HandlerFunc),
		log:   log,
	}

	ws.AddHandler(srv.dispatch)

	err = ws.Open()
	if err != nil {
		return nil, fmt.Errorf("could not open discord API session: %w", err)
	}

	return srv, nil
}

// Close the session with the Discord API.
func (s *Server) Close() error {
	return s.ws.Close()
}

// Register a new slash command with the Discord API session, if any error is
// encountered with it's configuration, this method will panic.
func (s *Server) Register(cmd *discordgo.ApplicationCommand, hn HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.hn[cmd.Name] = hn

	_, err := s.ws.ApplicationCommandCreate(s.appID, "", cmd)
	if err != nil {
		panic(err)
	}
}

func (s *Server) dispatch(sess *discordgo.Session, intr *discordgo.InteractionCreate) {
	if intr.Type != discordgo.InteractionApplicationCommand {
		s.log.Warn("received non-slash command", slog.String("type", intr.Type.String()))
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	req := &Request{
		Session:     sess,
		Command:     new(intr.ApplicationCommandData()),
		Interaction: intr.Interaction,
	}

	if req.Interaction.Member != nil {
		req.User = req.Interaction.Member.User
	} else if req.Interaction.User != nil {
		req.User = req.Interaction.User
	}

	hn, ok := s.hn[req.Command.Name]
	if !ok {
		s.log.Error("unknown command received", slog.String("name", req.Command.Name))
		return
	}

	ctx := s.base

	if s.Timeout != 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.Timeout)
		defer cancel()
	}

	res, err := hn(ctx, req)
	if err != nil {
		s.log.Error("error executing command", slog.String("error", err.Error()))
		return
	}

	if res != nil {
		err = s.ws.InteractionRespond(req.Interaction, res)
		if err != nil {
			s.log.Error("error responding to command", slog.String("error", err.Error()))
			return
		}
	}
}
