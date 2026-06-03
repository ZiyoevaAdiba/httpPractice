package auditLogger

import (
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"go.uber.org/zap"
	"net/http"
)

type AuditLogger struct {
	*zap.Logger
}

func New(devMode bool) *AuditLogger {
	var cfg zap.Config

	if devMode {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}
	cfg.EncoderConfig.TimeKey = "timestamp"
	cfg.EncoderConfig.LevelKey = ""
	cfg.EncoderConfig.CallerKey = ""

	cfg.OutputPaths = []string{"audit.txt"}
	var err error
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	return &AuditLogger{logger}
}

func (auditLogger *AuditLogger) recordUserAction(event models.Event) {
	auditLogger.Info(event.Report())
}

func (auditLogger *AuditLogger) EventConsumer(events <-chan models.Event) {
	for event := range events {
		auditLogger.recordUserAction(event)
	}
}

func PublishEvent(r *http.Request, ch chan<- models.Event, eventTitle string) {
	caller := getCurrentUser(r)
	event := models.NewEvent(caller, eventTitle)
	ch <- *event
}

func getCurrentUser(r *http.Request) string {
	return r.Header.Get("Authorization")
}
