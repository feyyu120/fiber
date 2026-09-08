package main

import (
	"log"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

type Client struct {
	UserId string
	conn   *websocket.Conn
}

type Messages struct {
	Sender string `json:"sender"`
	Text   string `json:"text"`
}

var chatHistory = make(map[string][]Messages)
var rooms = make(map[string]map[*websocket.Conn]Client)

func main() {
	app := fiber.New()

	app.Get("/chat/:roomID/", func(c fiber.Ctx) error {
		roomID := c.Params("roomID")
		message := chatHistory[roomID]
		if message == nil {
			return c.JSON([]Messages{})
		}
		return c.JSON(message)
	})

	app.Use("/ws", func(c fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws/:roomID/:id", websocket.New(func(c *websocket.Conn) {
		userID := c.Params("id")
		roomID := c.Params("roomID")

		newClient := Client{
			UserId: userID,
			conn:   c,
		}

		if rooms[roomID] == nil {
			rooms[roomID] = make(map[*websocket.Conn]Client)
		}

		// Add the new user to the GLOBAL phonebook
		rooms[roomID][c] = newClient

		var (
			mt  int
			msg []byte
			err error
		)

		// The Infinite Read Loop
		for {
			if mt, msg, err = c.ReadMessage(); err != nil {
				log.Println("disconnected", err)
				delete(rooms[roomID], c)
				break
			}

			senderID := rooms[roomID][c].UserId

			saved := Messages{
				Sender: senderID,
				Text:   string(msg),
			}
			chatHistory[roomID] = append(chatHistory[roomID], saved)

			// 2. FIXED: The Broadcast loop is now INSIDE the read loop.
			// As soon as we read a message, we immediately send it to everyone!
			for connection, clientData := range rooms[roomID] {
				if connection == c {
					continue
				}
				err = connection.WriteMessage(mt, msg)
				if err != nil {
					log.Println("can't write to", clientData.UserId)
					connection.Close()
					delete(rooms[roomID], connection)
				}
			}
		}
	}))

	log.Println("server is running on port 3000")
	app.Listen(":3000", fiber.ListenConfig{DisableStartupMessage: true})
}
