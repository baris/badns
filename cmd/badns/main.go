package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/baris/badns/pkg/glitch"

	"github.com/miekg/dns"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v3"
)

const (
	applicationName        = "badns"
	applicationVersion     = "0.0.1"
	applicationDescription = "Mess up DNS responses that are otherwise perfectly valid."
)

var log = logrus.WithFields(logrus.Fields{"app": applicationName})

func initLogrus(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	logrus.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: time.RFC822,
		FullTimestamp:   true,
	})

	if level, err := logrus.ParseLevel(cmd.String("log-level")); err == nil {
		logrus.SetLevel(level)
	} else {
		log.Error(err)
		logrus.SetLevel(logrus.InfoLevel)
	}
	return ctx, nil
}

func start(ctx context.Context, cmd *cli.Command) error {
	addr := fmt.Sprintf(":%d", cmd.Int("port"))
	net := "udp"
	if cmd.Bool("tcp") {
		net = "tcp"
	}
	handler := BaDNSHandler{hostPrefix: cmd.String("host-prefix")}

	enableGlitches(cmd, &handler)

	server := dns.Server{Addr: addr, Net: net, Handler: handler}
	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("failed to start the server: %w", err)
	}
	return nil
}

func enableGlitches(cmd *cli.Command, handler *BaDNSHandler) {
	g := glitch.Ttl{TTL: int(cmd.Int("ttl"))}
	handler.AddGlitch(g)

	if cmd.Int("delay") > 0 {
		handler.AddGlitch(
			glitch.Delay{Duration: 3 * time.Second},
		)
	}

	if cmd.Bool("no-answer") {
		handler.AddGlitch(
			glitch.LimitAnswers{Limit: 0},
		)
	}

	if cmd.Int("limit-answers") > -1 {
		handler.AddGlitch(
			glitch.LimitAnswers{Limit: int(cmd.Int("limit-answers"))},
		)
	}

	if cmd.String("replace-type") != "" {
		handler.AddGlitch(
			glitch.ReplaceType{Type: cmd.String("replace-type")},
		)
	}
}

func main() {
	cmd := &cli.Command{
		Name:    applicationName,
		Version: applicationVersion,
		Usage:   applicationDescription,
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Value:   53,
				Usage:   "Listen port(default=53)",
			},
			&cli.BoolFlag{
				Name:  "tcp",
				Usage: "Listen on TCP",
			},
			&cli.StringFlag{
				Name:    "log-level",
				Aliases: []string{"l", "log_level"},
				Value:   "info",
				Usage:   "Logging level (debug, info, warn, error, fatal, panic) (default=info)",
			},
			&cli.IntFlag{
				Name:  "ttl",
				Value: 1,
				Usage: "Force TTL to the given value for all responses (default=1)",
			},
			&cli.StringFlag{
				Name:  "host-prefix",
				Value: "",
				Usage: "Only apply glitches if query hostname matches the prefix",
			},
			&cli.IntFlag{
				Name:  "delay",
				Value: 0,
				Usage: "Delay DNS responses (default=0 seconds)",
			},
			&cli.BoolFlag{
				Name:  "no-answer",
				Usage: "Remove answer section from DNS responses",
			},
			&cli.StringFlag{
				Name:  "replace-type",
				Value: "",
				Usage: "Replace RR types with set value (i.e. MX) or define a mapping (i.e. A:AAAA)",
			},
			&cli.IntFlag{
				Name:  "limit-answers",
				Value: -1,
				Usage: "Limit the number of answers in the responses (default=-1, unlimited)",
			},
		},
		Before: initLogrus,
		Action: start,
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

}
