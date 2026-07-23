package websocket

import (
	"context"
	"crypto/rsa"
	"fmt"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/pkg/httpmiddleware"

	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Same-origin isn't enforced here — every subscription is already
	// gated by authorizeRoom below (JWT + org-ownership for dashboard
	// rooms), so a permissive CheckOrigin doesn't widen what a connection
	// can actually read.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Handler serves the single GET /ws route — room membership (not a
// separate route per feature) is how a client picks what it wants pushed.
type Handler struct {
	hub         *Hub
	publicKey   *rsa.PublicKey
	eventClient *grpcclient.EventServiceClient
}

func NewHandler(hub *Hub, publicKey *rsa.PublicKey, eventClient *grpcclient.EventServiceClient) *Handler {
	return &Handler{hub: hub, publicKey: publicKey, eventClient: eventClient}
}

// Serve handles GET /ws?token=<JWT>&room=<room>[,<room>...]. Browsers
// can't set a custom Authorization header on a WebSocket upgrade request,
// so the token travels as a query param instead and is validated exactly
// like every REST call otherwise would be.
func (h *Handler) Serve(c echo.Context) error {
	req := c.Request()
	if token := c.QueryParam("token"); token != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Authorization", "Bearer "+token)
	}
	claims, err := httpmiddleware.ParseBearerToken(req, h.publicKey)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
	}

	roomsParam := c.QueryParam("room")
	if roomsParam == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room query param required")
	}
	rooms := strings.Split(roomsParam, ",")
	for _, room := range rooms {
		if err := h.authorizeRoom(req.Context(), room, claims); err != nil {
			return echo.NewHTTPError(http.StatusForbidden, err.Error())
		}
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	client := newClient(conn)
	for _, room := range rooms {
		h.hub.Register(room, client)
	}
	go func() {
		client.writePump()
		for _, room := range rooms {
			h.hub.Unregister(room, client)
		}
	}()
	go client.readPump()
	return nil
}

// authorizeRoom: seatmap:<eventID>/checkin:<eventID> are open to any
// authenticated user (read-only, not sensitive). dashboard:<eventID>
// (FR-ORG-011) requires the caller's org to own the event — reusing
// event-service's own GetEvent ownership enforcement (it already errors
// on an org_id mismatch) instead of duplicating that comparison here.
func (h *Handler) authorizeRoom(ctx context.Context, room string, claims *httpmiddleware.Claims) error {
	kind, eventID, ok := strings.Cut(room, ":")
	if !ok || eventID == "" {
		return fmt.Errorf("malformed room %q", room)
	}
	switch kind {
	case "seatmap", "checkin":
		return nil
	case "dashboard":
		if _, err := h.eventClient.GetEvent(ctx, &eventv1.GetEventRequest{EventId: eventID, OrgId: claims.OrgID}); err != nil {
			return fmt.Errorf("not authorized for this event's dashboard")
		}
		return nil
	default:
		return fmt.Errorf("unknown room kind %q", kind)
	}
}
