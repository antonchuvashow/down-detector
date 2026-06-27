package main

import (
	"context"
	"database/sql"
	"errors"
	nethttp "net/http"
	"os/signal"
	"reflect"
	"syscall"
	"time"

	"go.uber.org/zap"

	mygin "detector/internal/infrastructure/api/gin"
	apiinspector "detector/internal/infrastructure/api/inspector"
	apireport "detector/internal/infrastructure/api/report"
	apiroute "detector/internal/infrastructure/api/route"
	apisuperset "detector/internal/infrastructure/api/superset"
	"detector/internal/infrastructure/client/superset"
	"detector/internal/infrastructure/inspector/composite"
	"detector/internal/infrastructure/inspector/http"
	"detector/internal/infrastructure/inspector/ping"
	"detector/internal/infrastructure/repository/clickhouse/chconn"
	"detector/internal/infrastructure/repository/clickhouse/chreport"
	"detector/internal/infrastructure/repository/clickhouse/chroute"
	"detector/internal/infrastructure/repository/postgres"
	"detector/internal/infrastructure/repository/postgres/pgroute"
	"detector/internal/infrastructure/repository/postgres/pgrouteassignment"
	inspectorapp "detector/internal/inspector/application"
	inspector "detector/internal/inspector/domain"
	reportapp "detector/internal/report/application"
	routeapp "detector/internal/route/application"
	schedulerapp "detector/internal/scheduler/application"
	"detector/internal/scheduler/application/submitter"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	postgresConfig := postgres.ConfigFromEnv()
	postgresConn, err := postgres.New(postgresConfig)
	if err != nil {
		panic(err)
	}

	reportSubmitterDescriptor := reportSubmitterDescriptorFromEnv()

	routeRepo := pgroute.NewRepository(postgresConn)

	// FIXME: not really clear if the function should return the channel
	routeService, eventChannel := routeapp.NewService(routeRepo)
	bridge := createBridge(postgresConn)

	logger, _ := zap.NewDevelopment()
	defer func(logger *zap.Logger) {
		_ = logger.Sync()
	}(logger)
	processor := reportapp.NewPrintProcessor(logger)
	conn, err := chconn.New(chconn.ConfigFromEnv())
	if err != nil {
		panic(err)
	}

	reportsaver := chreport.NewRepository(conn, logger)
	chrouteListener := chroute.NewEventListener(conn, logger, eventChannel)
	go chrouteListener.Listen(ctx)

	reportService := reportapp.NewService(processor, reportsaver)
	printSubmitter := submitter.NewReportSubmitter(reportService, reportSubmitterDescriptor)

	cronJob := schedulerCronJobFromEnv()

	sch := schedulerapp.NewScheduler(routeService, bridge, printSubmitter, cronJob, logger)
	err = sch.Start(ctx)
	if err != nil {
		logger.Error(err.Error())
	}
	supersetConfig, err := superset.ConfigFromEnv()
	if err != nil {
		panic(err)
	}
	guestDescriptor := superset.GuestDescriptorFromEnv()

	handlers := mygin.Handlers{
		Route:     apiroute.NewHandler(routeService),
		Inspector: apiinspector.NewHandler(bridge),
		Report:    apireport.NewHandler(reportService),
		Superset: apisuperset.NewHandler(
			superset.NewClient(supersetConfig, logger),
			guestDescriptor,
			apisuperset.DashboardsFromEnv(),
			getEnv("SUPERSET_URL", "http://localhost:8088"),
			logger),
	}

	srv := mygin.NewServer(mygin.ConfigFromEnv(handlers))
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			logger.Error(err.Error())
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error(err.Error())
	}

	if err := sch.Stop(); err != nil {
		logger.Error(err.Error())
	}
}

func createBridge(postgresConn *sql.DB) *inspectorapp.RouteInspectorBridge {
	repo := pgrouteassignment.NewRepository(postgresConn)

	registry := inspector.NewFactoryRegistry()
	registry.Register("ping", reflect.TypeFor[*ping.Inspector](), &ping.InspectorFactory{})
	registry.Register("http", reflect.TypeFor[*http.Inspector](), &http.InspectorFactory{})
	registry.Register("composite", reflect.TypeFor[*composite.Inspector](), &composite.InspectorFactory{})

	riBridge := inspectorapp.NewRouteInspectorBridge(&registry, repo)

	return &riBridge
}
