package integration_tests

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"

	"appreg/internal/appreg/config"
)

const moduleID = "appreg"

const testProducts = `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
    description: Презентации
    icon: slides
    entrypoint: /slides/
    access:
      resource: slides
      actions: [ view, edit ]
  - id: cinema
    name: Cinema
    description: Кинотеатр
    icon: cinema
    entrypoint: /
    access:
      resource: cinema
      actions: [ view ]
`

var testEnv *environment

type environment struct {
	conf    config.Env
	network *testcontainers.DockerNetwork
	closers []func() error
}

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) (exitCode int) {
	testEnv = &environment{}
	defer func() {
		err := testEnv.close()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			exitCode = 1
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	err := testEnv.prepare(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func (e *environment) prepare(ctx context.Context) error {
	_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	err := envconfig.Process("integration_defaults", &e.conf)
	if err != nil {
		return err
	}

	e.network, err = network.New(ctx)
	if err != nil {
		return err
	}
	e.closers = append(e.closers, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return e.network.Remove(ctx)
	})

	err = e.startBroker(ctx)
	if err != nil {
		return err
	}

	e.conf.App.GraceTimeout = time.Second
	e.conf.Registry.SyncInterval = 200 * time.Millisecond

	service, err := e.startApplication(ctx, "service")
	if err != nil {
		return err
	}
	e.conf.HTTP.Address, err = containerAddress(ctx, service, "8082/tcp")
	if err != nil {
		return err
	}
	e.conf.GRPC.Address, err = containerAddress(ctx, service, "8081/tcp")
	return err
}

func (e *environment) startBroker(ctx context.Context) error {
	broker, err := e.startContainer(ctx, testcontainers.ContainerRequest{
		Image:        "rabbitmq:4.1-alpine",
		ExposedPorts: []string{"5672/tcp"},
		Networks:     []string{e.network.Name},
		NetworkAliases: map[string][]string{
			e.network.Name: {"rabbitmq"},
		},
		Env: map[string]string{
			"RABBITMQ_DEFAULT_USER": "integration",
			"RABBITMQ_DEFAULT_PASS": "integration-password",
		},
		WaitingFor: wait.ForLog("Server startup complete").WithStartupTimeout(time.Minute),
	})
	if err != nil {
		return err
	}
	address, err := containerAddress(ctx, broker, "5672/tcp")
	if err != nil {
		return err
	}
	brokerURL := &url.URL{
		Scheme: "amqp",
		User:   url.UserPassword("integration", "integration-password"),
		Host:   address,
		Path:   "/",
	}
	e.conf.AMQP.URL = brokerURL.String()
	return nil
}

func (e *environment) startApplication(ctx context.Context, command string) (testcontainers.Container, error) {
	prefix := strings.ToUpper(moduleID) + "_"
	return e.startContainer(ctx, testcontainers.ContainerRequest{
		Image:        "distributed-programming-appreg:integration",
		Cmd:          []string{command},
		ExposedPorts: []string{"8081/tcp", "8082/tcp"},
		NetworkAliases: map[string][]string{
			e.network.Name: {moduleID + "-" + command},
		},
		Networks: []string{e.network.Name},
		Files: []testcontainers.ContainerFile{{
			Reader:            strings.NewReader(testProducts),
			ContainerFilePath: "/products.yaml",
			FileMode:          0o644,
		}},
		Env: map[string]string{
			prefix + "AMQP_URL":               "amqp://integration:integration-password@rabbitmq:5672/",
			prefix + "HTTP_ADDRESS":           ":8082",
			prefix + "GRPC_ADDRESS":           ":8081",
			prefix + "REGISTRY_PATH":          "/products.yaml",
			prefix + "REGISTRY_SYNC_INTERVAL": e.conf.Registry.SyncInterval.String(),
			prefix + "APP_GRACE_TIMEOUT":      e.conf.App.GraceTimeout.String(),
		},
		WaitingFor: wait.ForHTTP("/healthz").WithPort("8082/tcp").WithStatusCodeMatcher(func(status int) bool {
			return status == http.StatusNoContent
		}).WithStartupTimeout(time.Minute),
	})
}

func (e *environment) startContainer(ctx context.Context, request testcontainers.ContainerRequest) (testcontainers.Container, error) {
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: request,
		Started:          true,
	})
	if container != nil {
		e.closers = append(e.closers, func() error {
			return testcontainers.TerminateContainer(container)
		})
	}
	return container, err
}

func (e *environment) close() error {
	var errs []error
	for i := len(e.closers) - 1; i >= 0; i-- {
		errs = append(errs, e.closers[i]())
	}
	return errors.Join(errs...)
}

func containerAddress(ctx context.Context, container testcontainers.Container, port string) (string, error) {
	host, err := container.Host(ctx)
	if err != nil {
		return "", err
	}
	mappedPort, err := container.MappedPort(ctx, port)
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, mappedPort.Port()), nil
}
