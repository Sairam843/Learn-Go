package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"learn_GO/models"
	"learn_GO/repo"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

func Socket(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	WebSocket(w, r, ctx)
}

func WebSocket(w http.ResponseWriter, r *http.Request, ctx context.Context) {

	var clients = make(map[int]map[*websocket.Conn]bool)

	var mu sync.Mutex

	upgrade := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	connection, err := upgrade.Upgrade(w, r, nil)

	if err != nil {
		http.Error(w, "WebSocket upgrade failed", http.StatusInternalServerError)
		return
	}

	defer connection.Close()

	_, msg, err := connection.ReadMessage()

	if err != nil {
		http.Error(w, "init message failed:", http.StatusInternalServerError)
		return
	}

	var initData models.ClientMessage

	if err := json.Unmarshal(msg, &initData); err != nil || initData.Action != "init" {
		http.Error(w, "invalid init format:", http.StatusInternalServerError)
		return
	}

	var initPayload models.InitPayload

	if err := json.Unmarshal(initData.Payload, &initPayload); err != nil || initPayload.UserID <= 0 {
		log.Println("Invalid user_id")
		return
	}

	if err := connection.WriteJSON(map[string]string{
		"status":  "connected",
		"message": "WebSocket connection initialized",
	}); err != nil {
		log.Println("Failed to send init confirmation:", err)
	}

	userId := initPayload.UserID

	mu.Lock()

	if clients[userId] == nil {
		clients[userId] = make(map[*websocket.Conn]bool)
	}

	clients[userId][connection] = true

	mu.Unlock()

	defer func() {
		mu.Lock()

		delete(clients[userId], connection)

		if len(clients[userId]) == 0 {
			delete(clients, userId)
		}

		mu.Unlock()

	}()

	for {
		_, msg, err := connection.ReadMessage()

		if err != nil {
			log.Println("read error:", err)
			break
		}

		var req models.ClientMessage
		if err := json.Unmarshal(msg, &req); err != nil {
			log.Println("bad request format:", err)
			continue
		}

		switch req.Action {

		case "add_message":

			var p models.AddMessagePayload

			if err := json.Unmarshal(req.Payload, &p); err != nil {
				log.Println("bad add_message payload:", err)
				continue
			}

			var noti models.Notification

			err = repo.DB.QueryRow(ctx, `INSERT INTO notifications (user_id, message)
			VALUES ($1, $2)
			RETURNING id, user_id, message, is_read`,
				noti.UserID, p.Message).Scan(&noti.ID, &noti.UserID, &noti.Message, &noti.IsRead)

			if err != nil {
				log.Println("insert failed:", err)
				continue
			}

			mu.Lock()
			for c := range clients[userId] {
				_ = c.WriteJSON(noti)
			}
			mu.Unlock()

		case "get_messages":
			var p models.GetMessagesPayload
			if err := json.Unmarshal(req.Payload, &p); err != nil {
				log.Println("bad get_messages payload:", err)
				continue
			}

			query := `SELECT id, user_id, message, is_read FROM notifications WHERE user_id = $1`
			if !p.IncludeRead {
				query += ` AND is_read = false`
			}
			rows, err := repo.DB.Query(ctx, query, userId)
			if err != nil {
				log.Println("query failed:", err)
				continue
			}
			var notifs []models.Notification
			for rows.Next() {
				var n models.Notification
				_ = rows.Scan(&n.ID, &n.UserID, &n.Message, &n.IsRead)
				notifs = append(notifs, n)

				fmt.Println("ss", n)
			}
			rows.Close()

			_ = connection.WriteJSON(notifs)
		}

	}

}
