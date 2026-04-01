package handler

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"fh5_web/database"
	"fh5_web/model"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// DeviceConn holds a WebSocket connection for a device
type DeviceConn struct {
	Conn       *websocket.Conn
	DeviceCode string
	DeviceID   uint
	mu         sync.Mutex
}

// WSMessage is the JSON message format for WebSocket communication
type WSMessage struct {
	Type    string          `json:"type"` // heartbeat, task, task_result, register
	Payload json.RawMessage `json:"payload"`
}

type TaskPayload struct {
	TaskID           uint   `json:"task_id"`
	Account          string `json:"account"`
	Password         string `json:"password"`
	PurchaseQuantity int    `json:"purchase_quantity"`
}

type TaskResultPayload struct {
	TaskID  uint   `json:"task_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// DeviceManager manages all connected device WebSocket connections
var DeviceManager = &deviceManager{
	devices: make(map[string]*DeviceConn),
}

type deviceManager struct {
	devices map[string]*DeviceConn
	mu      sync.RWMutex
}

func (dm *deviceManager) Register(code string, conn *DeviceConn) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.devices[code] = conn
}

func (dm *deviceManager) Unregister(code string) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	delete(dm.devices, code)
}

func (dm *deviceManager) Get(code string) *DeviceConn {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.devices[code]
}

func (dm *deviceManager) SendTask(deviceCode string, payload TaskPayload) error {
	conn := dm.Get(deviceCode)
	if conn == nil {
		return http.ErrNotSupported
	}
	data, _ := json.Marshal(payload)
	msg := WSMessage{Type: "task", Payload: data}
	conn.mu.Lock()
	defer conn.mu.Unlock()
	return conn.Conn.WriteJSON(msg)
}

// HandleDeviceWS handles WebSocket connections from device clients
func HandleDeviceWS(c *gin.Context) {
	deviceCode := c.Query("device_code")
	deviceName := c.Query("device_name")
	if deviceCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "device_code is required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Register or update device in DB
	var device model.Device
	result := database.DB.Where("device_code = ?", deviceCode).First(&device)
	now := time.Now()
	if result.Error != nil {
		device = model.Device{
			DeviceCode:    deviceCode,
			Name:          deviceName,
			Status:        "online",
			LastHeartbeat: &now,
		}
		database.DB.Create(&device)
	} else {
		device.Status = "online"
		device.LastHeartbeat = &now
		if deviceName != "" {
			device.Name = deviceName
		}
		database.DB.Save(&device)
	}

	dc := &DeviceConn{
		Conn:       conn,
		DeviceCode: deviceCode,
		DeviceID:   device.ID,
	}
	DeviceManager.Register(deviceCode, dc)
	defer func() {
		DeviceManager.Unregister(deviceCode)
		database.DB.Model(&device).Update("status", "offline")
	}()

	log.Printf("Device connected: %s (ID: %d)", deviceCode, device.ID)

	// Try to dispatch queued tasks to this newly connected device
	go DispatchQueuedTasks()

	for {
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Device %s disconnected: %v", deviceCode, err)
			break
		}

		switch msg.Type {
		case "heartbeat":
			now := time.Now()
			database.DB.Model(&device).Updates(map[string]interface{}{
				"last_heartbeat": &now,
				"status":         "online",
			})
			conn.WriteJSON(WSMessage{Type: "heartbeat_ack"})

		case "task_result":
			var result TaskResultPayload
			if err := json.Unmarshal(msg.Payload, &result); err != nil {
				log.Printf("Invalid task_result from %s: %v", deviceCode, err)
				continue
			}
			status := "completed"
			if !result.Success {
				status = "failed"
			}
			database.DB.Model(&model.Task{}).Where("id = ?", result.TaskID).Updates(map[string]interface{}{
				"status":         status,
				"result_message": result.Message,
			})
			// Set device back to online, then try to dispatch queued tasks
			database.DB.Model(&device).Update("status", "online")
			go DispatchQueuedTasks()
		}
	}
}

var dispatchMu sync.Mutex

// DispatchQueuedTasks assigns queued tasks to available online devices
func DispatchQueuedTasks() {
	dispatchMu.Lock()
	defer dispatchMu.Unlock()

	for {
		// Find a queued task without device (or with nil device)
		var task model.Task
		if err := database.DB.Where("status = ? AND device_id IS NULL", "queued").Order("id asc").First(&task).Error; err != nil {
			return // no more queued tasks
		}

		// Find a free online device
		var device model.Device
		if err := database.DB.Where("status = ?", "online").First(&device).Error; err != nil {
			return // no free device
		}

		// Assign device and set busy
		task.DeviceID = &device.ID
		database.DB.Save(&task)
		database.DB.Model(&device).Update("status", "busy")

		// Send task to device
		payload := TaskPayload{
			TaskID:           task.ID,
			Account:          task.Account,
			Password:         task.Password,
			PurchaseQuantity: task.PurchaseQuantity,
		}
		if err := DeviceManager.SendTask(device.DeviceCode, payload); err != nil {
			// Device disconnected
			task.DeviceID = nil
			task.Status = "queued"
			database.DB.Save(&task)
			database.DB.Model(&device).Update("status", "offline")
			continue
		}

		// Mark running
		task.Status = "running"
		database.DB.Save(&task)
		log.Printf("Dispatched queued task %d to device %s", task.ID, device.Name)
	}
}
