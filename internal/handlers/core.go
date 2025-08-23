package handlers

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type srv struct {
	engine *gin.Engine
}
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func logMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		var reqBody []byte
		if c.Request.Body != nil {
			var err error
			reqBody, err = io.ReadAll(c.Request.Body)
			if err != nil {
				logger.Error("cannot read body" + err.Error())
			}
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBody))

		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		logger.Debug("HTTP request",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("duration", time.Since(start)),
			slog.String("req_body", string(reqBody)),
			slog.String("res_body", blw.body.String()),
		)
	}
}

func New() *srv {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(logMiddleware(logger))
	return &srv{
		engine: r,
	}
}

func (s *srv) Router() *gin.RouterGroup {
	return s.engine.Group("/")
}

func (s *srv) Run() error {
	return s.engine.Run()
}
