package config

import (
	"os"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGet(t *testing.T) {
	Convey("Given an environment with no environment variables set", t, func() {
		os.Clearenv()
		cfg, err := Get()

		Convey("When the config values are retrieved", func() {
			Convey("Then there should be no error returned", func() {
				So(err, ShouldBeNil)
			})

			Convey("And the values should be set to the expected defaults", func() {
				So(cfg.ServerPort, ShouldEqual, ":8080")
				So(cfg.IsProduction, ShouldBeFalse)

				So(cfg.DatasbaseConfig.Host, ShouldEqual, "localhost")
				So(cfg.DatasbaseConfig.Port, ShouldEqual, "5432")
				So(cfg.DatasbaseConfig.User, ShouldEqual, "user")
				So(cfg.DatasbaseConfig.Password, ShouldEqual, "pass")
				So(cfg.DatasbaseConfig.DBName, ShouldEqual, "file_sharing")

				So(cfg.MinioConfig.Endpoint, ShouldEqual, "localhost:9000")
				So(cfg.MinioConfig.AccessKeyID, ShouldEqual, "minioadmin")
				So(cfg.MinioConfig.SecretAccessKey, ShouldEqual, "minioadmin")
				So(cfg.MinioConfig.UseSSL, ShouldBeFalse)
				So(cfg.MinioConfig.Buckets, ShouldResemble, map[string]string{"files": "files"})

				So(cfg.JWTConfig.SecretKey, ShouldEqual, "jwt_secret_key")
				So(cfg.JWTConfig.AccessTokenDuration, ShouldEqual, time.Minute*15)
				So(cfg.JWTConfig.RefreshTokenDuration, ShouldEqual, time.Hour*24*7)

				So(cfg.Argon2idConfig.Time, ShouldEqual, 1)
				So(cfg.Argon2idConfig.Memory, ShouldEqual, 64*1024)
				So(cfg.Argon2idConfig.Threads, ShouldEqual, 4)
				So(cfg.Argon2idConfig.KeyLen, ShouldEqual, 32)
				So(cfg.Argon2idConfig.SaltLen, ShouldEqual, 16)
			})
		})
	})

	Convey("Given an environment with some environment variables set", t, func() {
		err := os.Setenv("SERVER_PORT", ":9090")
		So(err, ShouldBeNil)

		err = os.Setenv("POSTGRES_HOST", "environment_host")
		So(err, ShouldBeNil)

		Convey("When the config values are retrieved", func() {
			cfg, err := Get()

			Convey("Then there should be no error returned", func() {
				So(err, ShouldBeNil)
			})

			Convey("And the overridden value should be used", func() {
				So(cfg.ServerPort, ShouldEqual, ":9090")
				So(cfg.DatasbaseConfig.Host, ShouldEqual, "environment_host")
			})

			Convey("And other values should still be set to defaults", func() {
				So(cfg.DatasbaseConfig.Port, ShouldEqual, "5432")
				So(cfg.DatasbaseConfig.User, ShouldEqual, "user")
				So(cfg.DatasbaseConfig.Password, ShouldEqual, "pass")
				So(cfg.DatasbaseConfig.DBName, ShouldEqual, "file_sharing")
			})
		})
	})
}
