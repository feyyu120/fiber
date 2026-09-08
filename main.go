package main

import (
	"log"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/contrib/v3/websocket/event"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

var roomMember = make(map[string]map[string]bool)

func main() {
	app := fiber.New()
	app.Use(logger.New())

	app.Use("/ws", func(c fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	var totalMessage = 0
	event.On(event.EventMessage, func(payload *event.EventPayload) {
		totalMessage++
		log.Println(totalMessage)
	})

	app.Get("/ws/:roomID/:id", event.New(func(kws *event.Websocket) {
		roomID := kws.Params("roomID")
		userID := kws.Params("id")
		kws.SetAttribute("userID", userID)
		kws.SetAttribute("roomID", roomID)
		socketUUID := kws.GetUUID()

		if roomMember[roomID] == nil {
			roomMember[roomID] = make(map[string]bool)
		}
		roomMember[roomID][socketUUID] = true

		kws.On(event.EventMessage, func(p *event.EventPayload) {

			currentRoom, ok := p.Kws.GetAttribute("roomID").(string)
			if !ok {
				log.Println("roomID missing")
				return
			}

			var targetUUID []string
			for UUID := range roomMember[currentRoom] {
				if UUID != p.SocketUUID {
					targetUUID = append(targetUUID, UUID)
				}
			}

			//broadcast
			if len(targetUUID) > 0 {
				event.EmitToList(targetUUID, p.Data, event.TextMessage)
			}

		})
		kws.On(event.EventDisconnect, func(p *event.EventPayload) {

			delete(roomMember[roomID], p.SocketUUID)
			log.Printf("disconnect %s from %s", userID, roomID)
			log.Println(len(roomMember[roomID]))

			if len(roomMember[roomID]) == 0 {
				delete(roomMember, roomID)

			}
		})

	}))
	app.Post("/admin/maintain", func(c fiber.Ctx) error {
		event.Broadcast([]byte("server is under maintenance"), event.TextMessage)

		return c.SendString("warning sent")

	})
	log.Println("server is running")
	app.Listen(":3000", fiber.ListenConfig{DisableStartupMessage: true})

}
