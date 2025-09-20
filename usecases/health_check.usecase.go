package usecases

import (
	"context"
	"sync"
	"time"

	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
	"github.com/valyala/fasthttp"
)

type healthCheckUsecase struct {
	DB *databases.Postgres
}

type IHealthCheckUsecase interface {
	HealthCheckInspect(ctx context.Context, requestHeader *fasthttp.RequestHeader) responseutils.HealthCheckResponse
}

func NewHealthCheckUsecase(db *databases.Postgres) IHealthCheckUsecase {
	return &healthCheckUsecase{
		DB: db,
	}
}

// HealthChecker implements IHealthCheckUsecase.
func (u *healthCheckUsecase) HealthCheckInspect(ctx context.Context, requestHeader *fasthttp.RequestHeader) (response responseutils.HealthCheckResponse) {
	var (
		defaultTimeout = 10 * time.Second
		wg             sync.WaitGroup
		mu             sync.Mutex
	)

	response.Database = "OK"
	wg.Add(1)

	// Check Database asynchronously
	go func() {
		defer wg.Done()

		sqlDb, err := u.DB.DB.DB()
		if err != nil {
			mu.Lock()
			response.Database = err.Error()
			mu.Unlock()
		}

		ctxDB, cancel := context.WithTimeout(context.Background(), defaultTimeout)
		defer cancel()

		if sqlDb.PingContext(ctxDB); err != nil {
			mu.Lock()
			response.Database = err.Error()
			mu.Unlock()
		}
	}()

	wg.Wait()
	return response
}
