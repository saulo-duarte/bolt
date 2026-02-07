package gopherrouter

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"
)

func Logger() HandlerFunc {
	return func(c *Context) {
		t := time.Now()

		c.Next()

		latency := time.Since(t)
		fmt.Printf("[Gopher] %v | %13v | %s %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"),
			latency,
			c.Request.Method,
			c.Request.URL.Path,
		)
	}
}

func CORS() HandlerFunc {
	return func(c *Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.Writer.WriteHeader(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func Recovery() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if err := recover(); err != nil {
				message := fmt.Sprintf("%s", err)
				log.Printf("Panic recuperado: %s\n\n", message)

				trace(message)

				c.JSON(http.StatusInternalServerError, map[string]string{
					"error": "Internal Server Error",
				})
			}
		}()

		c.Next()
	}
}

func trace(message string) {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	fmt.Printf("Stack Trace:\n")
	for _, pc := range pcs[:n] {
		fn := runtime.FuncForPC(pc)
		file, line := fn.FileLine(pc)
		fmt.Printf("\t%s:%d\n", file, line)
	}
}
