package aigyptos

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/odysseia-greek/agora/archytas"
	"github.com/odysseia-greek/agora/hesiodos"
	"github.com/odysseia-greek/agora/plato/config"
	"github.com/odysseia-greek/agora/plato/logging"
	aristophanes "github.com/odysseia-greek/attike/aristophanes/comedy"
)

func CreateNewConfig(ctx context.Context) (*ExtendedServiceImpl, error) {
	start := time.Now()
	tracer, err := aristophanes.NewClientTracer(aristophanes.DefaultAddress)
	if err != nil {
		return nil, fmt.Errorf("create tracing client: %w", err)
	}
	healthy := tracer.WaitForHealthyState()
	if !healthy {
		logging.Error("tracing service not ready - restarting seems the only option")
		os.Exit(1)
	}

	streamer, err := tracer.Chorus(ctx)
	if err != nil {
		return nil, fmt.Errorf("create tracing stream: %w", err)
	}

	dionysiosAddress := config.StringFromEnv(config.EnvDionysiosService, "dionysios:50060")
	dionysiosClient, err := hesiodos.NewGenericGrpcClient[*DionysiosClient](
		dionysiosAddress,
		NewDionysiosClient,
	)
	if err != nil {
		return nil, err
	}

	cache, err := archytas.CreateBadgerClient()
	if err != nil {
		_ = dionysiosClient.Client.Close()
		return nil, err
	}

	version := os.Getenv(config.EnvVersion)
	elapsed := time.Since(start)

	logging.System(fmt.Sprintf(`Ptolemaios Configuration Overview:
- Initialization Time: %s
- Tracer Service:      %v (Address: %s)
- Dionysios Service:   configured (Address: %s)
- Archytas Cache:      ready
- Version:             %s
`,
		elapsed,
		healthy, aristophanes.DefaultAddress,
		dionysiosAddress,
		version,
	))

	return &ExtendedServiceImpl{
		Dionysios: dionysiosClient,
		Archytas:  cache,
		Version:   version,
		Streamer:  streamer,
	}, nil
}
