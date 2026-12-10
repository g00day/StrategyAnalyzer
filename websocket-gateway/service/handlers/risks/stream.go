package risks

import (
	"log"
	"time"

	s "websocket-gateway/service"
)

// Payload for SHUTDOWN risk alert
type ShutdownPayload struct {
	EventID        string  `json:"event_id"`
	Action         string  `json:"action"`
	MetricType     string  `json:"metric_type"`
	TriggeredValue float64 `json:"triggered_value"`
	ThresholdValue float64 `json:"threshold_value"`
}

// Starts a background push stream that sends SHUTDOWN message every 5 minutes
// until the done channel is closed or a write error occurs
func StreamRisks(client *s.Client, done <-chan struct{}) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	log.Println("Started risk push stream (interval: 5m)")

	for {
		select {
		case <-done:
			log.Println("Stopped risk push stream")
			return

		case <-ticker.C:
			msg := s.OutgoingWebsocketMessage{
				Type: "SHUTDOWN",
				Payload: ShutdownPayload{
					EventID:        "3fa85f64-5717-4562-b3fc-2c963f66afa6",
					Action:         "SHUTDOWN",
					MetricType:     "MDD_PCT",
					TriggeredValue: 10.42,
					ThresholdValue: 10.00,
				},
			}

			log.Println("Pushing SHUTDOWN risk event to client")
			if err := client.SendJSON(msg); err != nil {
				log.Printf("failed to push SHUTDOWN: %v", err)
				return
			}
		}
	}
}
