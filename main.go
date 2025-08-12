package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/archfella/DecentralizedChatApp/network"
	"github.com/archfella/DecentralizedChatApp/utils"
	"github.com/gorilla/websocket"
)

// ========== NODE ==========
var node *network.Node

// ========== WebSocket Upgrader ==========
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // allow all origins
	},
}

// ========== /login handler ==========
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// Parse JSON body
	var params map[string]string
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Log received parameters
	log.Println("Received parameters:", params)

	walletAddress, exists := params["wallet_address"]
	if !exists {
		http.Error(w, "Missing 'wallet_address' parameter", http.StatusBadRequest)
		return
	}

	signature, exists := params["signature"]
	if !exists {
		http.Error(w, "Missing 'signature' parameter", http.StatusBadRequest)
		return
	}
	fmt.Println("Wallet Address:", walletAddress)
	fmt.Println("Signature:", signature)
	priv, pub, err := utils.GenerateDeterministicKey(walletAddress, signature)
	if err != nil {
		http.Error(w, "Failed to generate keys", http.StatusInternalServerError)
		return
	}
	fmt.Println("Private-Public Key Pair Generated:")
	ip, err := utils.ExternalIP()
	if err != nil {
		http.Error(w, "Failed to get external IP", http.StatusInternalServerError)
		return
	}

	port, err := utils.RandomTCPPort()
	if err != nil {
		http.Error(w, "Failed to get random TCP port", http.StatusInternalServerError)
		return
	}

	fmt.Printf("IP: %s, Port: %d\n", ip, port)

	node = network.NewNode(priv, pub, walletAddress, handleMessage)
	// Start the node
	if err := node.Start(ip, port); err != nil {
		http.Error(w, "Failed to start node", http.StatusInternalServerError)
		node = nil // Reset node on error
		return
	}
	fmt.Println("Node started successfully")
	if len(os.Args) > 1 {
		// If a peer address is provided as a command line argument, connect to it
		peerAddress := os.Args[1]
		peer, err := node.Connect(peerAddress)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to connect to peer: %v", err), http.StatusInternalServerError)
			return
		}
		if peer == nil {
			http.Error(w, "Peer not found", http.StatusNotFound)
			return
		}
		log.Printf("Connected to peer: %s\n", peer.GetNickname())
		peer.RequestPeerList()
	} else {
		log.Println("No peer address provided, skipping connection.")
	}

	// Respond with a success message
	w.WriteHeader(http.StatusOK)
	dest, err := node.GetDestination()
	if err != nil {
		fmt.Fprintf(w, "Node started but failed to get destination address: %v", err)
		fmt.Printf("Error getting destination address: %v\n", err)
	} else {
		fmt.Fprintf(w, "Node spun up successfully with address: %s", dest)
		fmt.Printf("Node spun up successfully with address: %s\n", dest)
	}
}

var wsConnection *websocket.Conn = nil

// ========== /ws WebSocket handler ==========
func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade failed:", err)
		return
	}
	wsConnection = conn
	defer conn.Close()

	log.Println("WebSocket connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}
		log.Println("Received:", string(msg))
		jsonMsg := make(map[string]interface{})
		if err := json.Unmarshal(msg, &jsonMsg); err != nil {
			log.Println("Failed to unmarshal JSON:", err)
			continue
		}
		for key, value := range node.GetPeersMap() {
			fmt.Printf("Peer %s: %s\n", key, value.GetNickname())
		}
		peer := node.GetPeer(jsonMsg["contactId"].(string))
		if peer == nil {
			log.Println("Peer not found")
			jsonMsg["type"] = "not-found"
			msg, err = json.Marshal(jsonMsg)
			if err != nil {
				fmt.Print("error marshaling")
			}
			websocketErr := conn.WriteMessage(websocket.TextMessage, msg)
			if websocketErr != nil {
				fmt.Println("error sending message")
			}
			continue
		}
		peerMsg := map[string]interface{}{
			"type":      "message",
			"text":      jsonMsg["text"],
			"timestamp": jsonMsg["timestamp"],
			"contactId": node.GetNickname(),
		}
		peerMsgJSON, err := json.Marshal(peerMsg)
		if err != nil {
			fmt.Printf("error")
			continue
		}
		// Send the message to the peer
		peer.SendMessage(string(peerMsgJSON))
	}

}

func openBrowser(url string) {
	var err error

	switch runtime.GOOS {
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin": // macOS
		err = exec.Command("open", url).Start()
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}

	if err != nil {
		log.Println("Failed to open browser:", err)
	}
}

// ========== Main function ==========
func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	// Register routes
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/ws", wsHandler)

	// Start the server
	addr := "http://localhost:8080"
	go openBrowser(addr) // Launch browser in a goroutine

	fmt.Println("Server running at", addr)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Message handler that we inject into all Peers.
func handleMessage(message string, peer *network.Peer) {
	fmt.Println("New Message")
	wsConnection.WriteMessage(websocket.TextMessage, []byte(message))
}

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"

// 	"github.com/archfella/DecentralizedChatApp/network"
// 	"github.com/archfella/DecentralizedChatApp/utils"
// )

// // Message handler that we inject into all Peers.
// func handleMessage(message string, peer *network.Peer) {
// 	fmt.Printf("Received message from %s: %s\n", peer.GetNickname(), message)
// }

// func main() {

// 	/*
// 		Finds an IP address of the machine on the network.

// 		This is needed as a core part of the full node address.
// 		(full_node_address = node_address/peerID
// 	*/

// 	ip, err := utils.ExternalIP()
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	fmt.Println(ip)

// 	// Inject our node with the message handler
// 	node := network.NewNode(handleMessage)

// 	// Start the node on a random TCP port
// 	node.Start(ip, utils.RandomTCPPort())

// 	address, err := node.GetDestination()
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Println(address)

// 	// Connect to a peer
// 	var input string
// 	fmt.Print("Enter a peer address or enter to skip: ")

// 	consoleReader := bufio.NewReader(os.Stdin)
// 	input, _ = consoleReader.ReadString('\n')
// 	input = strings.TrimSpace(input) // Remove newline character

// 	if input != "" {
// 		// Try to connect to the remote peer via input address
// 		peer, err := node.Connect(input)

// 		if err != nil {
// 			panic(err)
// 		}

// 		if peer == nil {
// 			fmt.Println("Peer not found")
// 			return
// 		}
// 		err = peer.RequestPeerList()
// 		if err != nil {
// 			fmt.Println("Error requesting peer list:", err)
// 		}

// 		// Conversation loop
// 		for {
// 			fmt.Print("Enter message to send: ")
// 			msg, err := consoleReader.ReadString('\n')

// 			if err != nil {
// 				fmt.Println("Error reading message:", err)
// 				continue
// 			}
// 			msg = strings.TrimSpace(msg) // Remove newline character

// 			// End of conversation
// 			if msg == "" {
// 				break
// 			}

// 			// Send a message to the peer
// 			err = peer.SendMessage(msg)

// 			if err != nil {
// 				fmt.Println("Error sending message:", err)
// 				continue
// 			}
// 		}
// 		fmt.Println("Finished sending messages.")
// 	} else {
// 		fmt.Println("No peer address provided, skipping connection.")
// 	}

// 	select {} // Keep the main goroutine running
// }
