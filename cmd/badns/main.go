package main

import (
	"fmt"
	"os"
	"time"

	"github.com/baris/badns/pkg/glitch"
	"github.com/miekg/dns"
	"github.com/sirupsen/logrus"
	cliv2 "github.com/urfave/cli/v2"
)

const (
	applicationName        = "badns"
	applicationVersion     = "0.0.1"
	applicationDescription = "Mess up DNS responses that are otherwise perfectly valid."
)

var log = logrus.WithFields(logrus.Fields{"app": applicationName})

func initLogrus(ctx *cliv2.Context) error {
	logrus.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: time.RFC822,
		FullTimestamp:   true,
	})

	if level, err := logrus.ParseLevel(ctx.String("log_level")); err == nil {
		logrus.SetLevel(level)
	} else {
		log.Error(err)
		logrus.SetLevel(logrus.InfoLevel)
	}
	return nil
}

func start(ctx *cliv2.Context) error {
	addr := fmt.Sprintf(":%d", ctx.Int("port"))
	net := "udp"
	if ctx.Bool("tcp") {
		net = "tcp"
	}
	handler := BaDNSHandler{hostPrefix: ctx.String("host-prefix")}

	enableGlitches(ctx, &handler)

	server := dns.Server{Addr: addr, Net: net, Handler: handler}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Failed to start the server", err)
	}
	return nil
}

func enableGlitches(ctx *cliv2.Context, handler *BaDNSHandler) {
	g := glitch.Ttl{TTL: ctx.Int("ttl")}
	handler.AddGlitch(g)

	if ctx.Int("delay") > 0 {
		handler.AddGlitch(
			glitch.Delay{Duration: 3 * time.Second},
		)
	}

	if ctx.Bool("no-answer") {
		handler.AddGlitch(
			glitch.LimitAnswers{Limit: 0},
		)
	}

	if ctx.Int("limit-answers") > -1 {
		handler.AddGlitch(
			glitch.LimitAnswers{Limit: ctx.Int("limit-answers")},
		)
	}

	if ctx.String("replace-type") != "" {
		handler.AddGlitch(
			glitch.ReplaceType{Type: ctx.String("replace-type")},
		)
	}
}

func main() {
	app := &cliv2.App{
		Name:    applicationName,
		Version: applicationVersion,
		Usage:   applicationDescription,
		Flags: []cliv2.Flag{
			&cliv2.IntFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Value:   53,
				Usage:   "Listen port(default=53)",
			},
			&cliv2.BoolFlag{
				Name:  "tcp",
				Usage: "Listen on TCP",
			},
			&cliv2.StringFlag{
				Name:    "log_level",
				Aliases: []string{"l"},
				Value:   "info",
				Usage:   "Logging level (debug, info, warn, error, fatal, panic) (default=info)",
			},
			&cliv2.IntFlag{
				Name:  "ttl",
				Value: 1,
				Usage: "Force TTL to the given value for all responses (default=1)",
			},
			&cliv2.StringFlag{
				Name:  "host-prefix",
				Value: "",
				Usage: "Only apply glitches if query hostname matches the prefix",
			},
			&cliv2.IntFlag{
				Name:  "delay",
				Value: 0,
				Usage: "Delay DNS responses (default=0 seconds)",
			},
			&cliv2.BoolFlag{
				Name:  "no-answer",
				Usage: "Remove answer section from DNS responses",
			},
			&cliv2.StringFlag{
				Name:  "replace-type",
				Value: "",
				Usage: "Replace RR types with set value (i.e. MX) or define a mapping (i.e. A:AAAA)",
			},
			&cliv2.IntFlag{
				Name:  "limit-answers",
				Value: -1,
				Usage: "Limit the number of answers in the responses (default=-1, unlimited)",
			},
		},
		Before: initLogrus,
		Action: start,
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
