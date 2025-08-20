package health

import (
	"context"
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDoHealthCheck(t *testing.T) {
	Convey("Given a set of health checks", t, func() {
		healthChecks := map[string]HealthCheckFunc{
			"first_service":  func(ctx context.Context) error { return nil },
			"second_service": func(ctx context.Context) error { return nil },
		}

		hc := NewHealthChecker(healthChecks)

		Convey("When Check is called", func() {
			resp := hc.Check(context.Background())

			Convey("Then the status should be healthy", func() {
				So(resp["status"], ShouldEqual, "healthy")
			})

			Convey("And the details should indicate all services are healthy", func() {
				So(resp["details"].(map[string]string), ShouldResemble, map[string]string{
					"first_service":  "healthy",
					"second_service": "healthy",
				})
			})
		})
	})

	Convey("Given a set of health checks with an unhealthy service", t, func() {
		healthChecks := map[string]HealthCheckFunc{
			"healthy_service": func(ctx context.Context) error { return nil },
			"unhealthy_service": func(ctx context.Context) error {
				return errors.New("service is down")
			},
		}

		hc := NewHealthChecker(healthChecks)

		Convey("When Check is called", func() {
			resp := hc.Check(context.Background())

			Convey("Then the status should be unhealthy", func() {
				So(resp["status"], ShouldEqual, "unhealthy")
			})

			Convey("And the details should indicate which service is unhealthy", func() {
				So(resp["details"].(map[string]string), ShouldResemble, map[string]string{
					"healthy_service":   "healthy",
					"unhealthy_service": "service is down",
				})
			})
		})
	})
}
