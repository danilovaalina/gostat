package main

import (
	"fmt"
	"net/http"
	"net/http/pprof"
	"runtime"

	"github.com/labstack/echo/v5"
)

type MetricsServer struct {
	*echo.Echo
}

func NewMetricsServer() *MetricsServer {
	e := echo.New()

	s := &MetricsServer{Echo: e}

	// Основные метрики
	s.GET("/metrics", s.getMetrics)
	s.GET("/waste", s.waste)

	// Интеграция pprof с Echo
	// Стандартный pprof ожидает net/http, поэтому оборачиваем его
	p := s.Group("/debug/pprof")
	// Используем http.HandlerFunc(func_name) для преобразования
	p.GET("/", echo.WrapHandler(http.HandlerFunc(pprof.Index)))
	p.GET("/heap", echo.WrapHandler(pprof.Handler("heap")))
	p.GET("/symbol", echo.WrapHandler(http.HandlerFunc(pprof.Symbol)))
	p.GET("/profile", echo.WrapHandler(http.HandlerFunc(pprof.Profile)))
	p.GET("/trace", echo.WrapHandler(http.HandlerFunc(pprof.Trace)))
	p.GET("/allocs", echo.WrapHandler(pprof.Handler("allocs")))

	return s
}

func (s *MetricsServer) getMetrics(c *echo.Context) error {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	res := ""
	res += s.formatMetric("go_mem_alloc_bytes", "gauge", "Current heap allocation", m.Alloc)
	res += s.formatMetric("go_mem_total_alloc_bytes", "counter", "Cumulative bytes allocated", m.TotalAlloc)
	res += s.formatMetric("go_gc_count", "counter", "Number of GC cycles", uint64(m.NumGC))
	res += s.formatMetric("go_goroutines_count", "gauge", "Number of goroutines", uint64(runtime.NumGoroutine()))
	res += s.formatMetric("go_last_gc_time_seconds", "gauge", "Last GC timestamp", m.LastGC/1e9)

	return c.String(http.StatusOK, res)
}

// waste эндпоинт для генерации "мусора" в памяти
func (s *MetricsServer) waste(c *echo.Context) error {
	// Создаем слайс размером 20 МБ
	// Это заставит рантайм выделить память в куче
	sizeMB := 20
	dummy := make([]byte, sizeMB*1024*1024)

	// Чтобы компилятор не удалил бесполезную переменную dummy,
	// сделаем вид, что мы что-то в нее записываем
	dummy[0] = 1

	return c.String(200, fmt.Sprintf("Generated % d MB of garbage", sizeMB))
}

func (s *MetricsServer) formatMetric(name, mType, help string, val uint64) string {
	return fmt.Sprintf("# HELP %s %s\n# TYPE %s %s\n%s %d\n", name, help, name, mType, name, val)
}
