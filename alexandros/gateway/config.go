package gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/odysseia-greek/agora/hesiodos"
	"github.com/odysseia-greek/agora/plato/config"
	"github.com/odysseia-greek/agora/plato/logging"
	aristophanes "github.com/odysseia-greek/attike/aristophanes/comedy"
	arv1 "github.com/odysseia-greek/attike/aristophanes/gen/go/v1"
	"github.com/odysseia-greek/makedonia/antigonos/monophthalmus"
	eukleidesv1 "github.com/odysseia-greek/makedonia/eukleides/gen/go/v1"
	"github.com/odysseia-greek/makedonia/eukleides/geometrias"
	"github.com/odysseia-greek/makedonia/hefaistion/philia"
	"github.com/odysseia-greek/makedonia/parmenion/strategos"
	"github.com/odysseia-greek/makedonia/perdikkas/epimeleia"
	"github.com/odysseia-greek/makedonia/ptolemaios/aigyptos"
)

func CreateNewConfig(ctx context.Context) (*AlexandrosHandler, error) {
	start := time.Now()
	randomizer, err := config.CreateNewRandomizer()
	if err != nil {
		return nil, err
	}

	var tracer *aristophanes.ClientTracer
	var streamer arv1.TraceService_ChorusClient
	var eukleides *geometrias.CounterClient
	var eukleidesStreamer eukleidesv1.Eukleides_CreateNewEntryClient

	maxRetries := 10
	retryDelay := 3 * time.Second

	for i := 1; i <= maxRetries; i++ {
		tracer, err = aristophanes.NewClientTracer(aristophanes.DefaultAddress)
		if err == nil {
			break
		}

		logging.Error(fmt.Sprintf("failed to create tracer (attempt %d/%d): %s", i, maxRetries, err.Error()))

		if i < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	for i := 1; i <= maxRetries; i++ {
		streamer, err = tracer.Chorus(ctx)
		if err == nil {
			break
		}

		logging.Error(fmt.Sprintf("failed to create chorus streamer (attempt %d/%d): %s", i, maxRetries, err.Error()))
		if i < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	healthyTracer := false
	if tracer != nil {
		healthyTracer = tracer.WaitForHealthyState()
	}

	counterClientAddress := config.StringFromEnv("EUKLEIDES_SERVICE", "eukleides:50060")
	for i := 1; i <= maxRetries; i++ {
		eukleides, err = geometrias.NewEukleidesClient(counterClientAddress)
		if err == nil {
			break
		}

		logging.Error(fmt.Sprintf("failed to create counter (attempt %d/%d): %s", i, maxRetries, err.Error()))

		if i < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	for i := 1; i <= maxRetries; i++ {
		if eukleides == nil {
			break
		}
		eukleidesStreamer, err = eukleides.CreateNewEntry(ctx)
		if err == nil {
			break
		}

		logging.Error(fmt.Sprintf("failed to create eukleides streamer (attempt %d/%d): %s", i, maxRetries, err.Error()))
		if i < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	healthyEukleides := false
	if eukleides != nil {
		healthyEukleides = eukleides.WaitForHealthyState()
	}

	fuzzyClientAddress := config.StringFromEnv("ANTIGONOS_SERVICE", "antigonos:50060")
	fuzzyClient, err := hesiodos.NewGenericGrpcClient[*monophthalmus.FuzzyClient](
		fuzzyClientAddress,
		monophthalmus.NewAntigonosClient,
	)

	if err != nil {
		logging.Error(err.Error())
	}

	fuzzyClientHealthy := false
	if fuzzyClient != nil {
		fuzzyClientHealthy = fuzzyClient.Client.WaitForHealthyState()
	}

	phraseClientAddress := config.StringFromEnv("PARMENION_SERVICE", "parmenion:50060")
	phraseClient, err := hesiodos.NewGenericGrpcClient[*strategos.PhraseClient](
		phraseClientAddress,
		strategos.NewParmenionClient,
	)
	if err != nil {
		logging.Error(err.Error())
	}

	phraseClientHealthy := false
	if phraseClient != nil {
		phraseClientHealthy = phraseClient.Client.WaitForHealthyState()
	}

	exactClientAddress := config.StringFromEnv("HEFAISTION_SERVICE", "hefaistion:50060")
	exactClient, err := hesiodos.NewGenericGrpcClient[*philia.ExactClient](
		exactClientAddress,
		philia.NewHefaistionClient,
	)
	if err != nil {
		logging.Error(err.Error())
	}

	exactClientHealthy := false
	if exactClient != nil {
		exactClientHealthy = exactClient.Client.WaitForHealthyState()
	}

	partialClientAddress := config.StringFromEnv("PERDIKKAS_SERVICE", "perdikkas:50060")
	partialClient, err := hesiodos.NewGenericGrpcClient[*epimeleia.PartialClient](
		partialClientAddress,
		epimeleia.NewPerdikkasClient,
	)
	if err != nil {
		logging.Error(err.Error())
	}

	partialClientHealthy := false
	if partialClient != nil {
		partialClientHealthy = partialClient.Client.WaitForHealthyState()
	}

	extendedClientAddress := config.StringFromEnv("PTOLEMAIOS_SERVICE", "ptolemaios:50060")
	extendedClient, err := hesiodos.NewGenericGrpcClient[*aigyptos.ExtendedClient](
		extendedClientAddress,
		aigyptos.NewPtolemaiosClient,
	)
	if err != nil {
		logging.Error(err.Error())
	}

	extendedClientHealthy := false
	if extendedClient != nil {
		extendedClientHealthy = extendedClient.Client.WaitForHealthyState()
	}

	elapsed := time.Since(start)

	logging.System(fmt.Sprintf(`Alexandros Configuration Overview:
- Initialization Time: %s
- Tracer Service:      %v (Address: %s)
- Eukleides Service:   %v (Address: %s)
- Antigonos Service:   %v (Address: %s)
- Parmenion Service:   %v (Address: %s)
- Hefaistion Service:  %v (Address: %s)
- Perdikkas Service:   %v (Address: %s)
- Ptolemaios Service:  %v (Address: %s)
`,
		elapsed,
		healthyTracer, aristophanes.DefaultAddress,
		healthyEukleides, counterClientAddress,
		fuzzyClientHealthy, fuzzyClientAddress,
		phraseClientHealthy, phraseClientAddress,
		exactClientHealthy, exactClientAddress,
		partialClientHealthy, partialClientAddress,
		extendedClientHealthy, extendedClientAddress,
	))

	return &AlexandrosHandler{
		Streamer:        streamer,
		Randomizer:      randomizer,
		FuzzyClient:     fuzzyClient,
		ExactClient:     exactClient,
		PhraseClient:    phraseClient,
		ExtendedClient:  extendedClient,
		PartialClient:   partialClient,
		CounterStreamer: eukleidesStreamer,
		Counter:         eukleides,
	}, nil
}
