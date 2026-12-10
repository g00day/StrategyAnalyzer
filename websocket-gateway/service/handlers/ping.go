package trades

import (
	s "websocket-gateway/service"
)

func HandlePing(client *s.Client, req s.IncomingWebsocketMessage) error {

	resp := s.OutgoingWebsocketMessage{
		Type:      "PONG",
		RequestID: req.RequestID,
	}

	return client.SendJSON(resp)
}
