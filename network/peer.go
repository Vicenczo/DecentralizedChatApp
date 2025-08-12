package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/archfella/DecentralizedChatApp/utils"
	"github.com/libp2p/go-libp2p/core/crypto"
)

// Effectively just a 'messagebox.receive' function logic. We inject this inside of the 'main.go' func.
type messageHandler func(string, *Peer)

type Peer struct {
	Dest           string        `json:"dest"`       // -d flag value - example: "/ip4/172.20.10.2/tcp/8000/p2p/QmcjPdq5CXUe4sEcgdhhTJLfSWXFooqofCh4ynjV98PWxX"
	Nickname       string        `json:"nickname"`   // example: JohnDoe
	PublicKey      crypto.PubKey `json:"public_key"` // Public key of the peer
	messageHandler messageHandler
	rw             *bufio.ReadWriter
	node           *Node // Reference to the Node this Peer belongs to
}

func NewPeer(dest, nickname string, messageHandler messageHandler, rw *bufio.ReadWriter, node *Node) *Peer {
	return &Peer{
		Dest:           dest,
		Nickname:       nickname,
		messageHandler: messageHandler,
		rw:             rw,
		node:           node,
		PublicKey:      nil, // Public key can be set later if needed
	}
}

func (p *Peer) SetMessageHandler(handler messageHandler) {
	p.messageHandler = handler
}
func (p *Peer) GetDestination() string {
	return p.Dest
}
func (p *Peer) GetNickname() string {
	return p.Nickname
}
func (p *Peer) GetReadWriter() *bufio.ReadWriter {
	return p.rw
}

func (p *Peer) SetReadWriter(rw *bufio.ReadWriter) {
	p.rw = rw
}

func (p *Peer) SetNickname(nickname string) {
	p.node.mu.Lock()
	defer p.node.mu.Unlock()
	delete(p.node.peers, p.Nickname) // Remove old nickname from peers map
	p.Nickname = nickname
	p.node.peers[nickname] = p
}

func (p *Peer) _sendMessage(message string) error {
	_, err := p.rw.WriteString(message + "\n")
	if err != nil {
		return err
	}
	return p.rw.Flush()
}

// Receive messages from the Peer and handle them according to the Header.
func (p *Peer) awaitMessages() {
	defer func() {
		fmt.Printf("Peer %s disconnected. Removing from peers list.\n", p.Nickname)
		p.node.removePeer(p.Nickname)
	}()
	for {

		// Read the message from the read buffer.
		message, err := p.rw.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return
			}
			fmt.Println("Error reading message:", err)
			return
		}

		message = strings.TrimSpace(message) // Remove the newline character
		msgBytes := []byte(message)
		netMsg, err := UnmarshalNetworkMessage(msgBytes) // Unmarshal the message to check its type
		if err != nil {
			fmt.Println("Error unmarshalling message:", err)
			continue // If unmarshalling fails, skip this message
		}

		// Connection initialization protocol.
		switch netMsg.Type {
		case TYPE_USER_MESSAGE: // Handle the default user message.

			if p.messageHandler != nil {
				p.messageHandler(netMsg.Content, p)
			}

		case TYPE_LIST_REQUEST: // Handle the request for the peer list.
			fmt.Printf("Received peer list request from %s\n", netMsg.From)
			peerList := make([]string, 0, len(p.node.peers))
			for _, peer := range p.node.peers {
				// Exclude the peer that sent the request
				if peer.Nickname != netMsg.From {
					peerList = append(peerList, peer.Dest)
				}
			}

			contentBytes, err := json.Marshal(peerList) // Convert the peer list to JSON
			if err != nil {
				fmt.Println("Error marshalling peer list:", err)
				continue
			}

			responseMsg := &networkMessage{
				Type:    TYPE_LIST_RESPONSE,
				From:    p.Nickname,
				To:      netMsg.From,
				Content: string(contentBytes),
			}

			responseBytes, err := responseMsg.Marshal()
			if err != nil {
				fmt.Println("Error marshalling response message:", err)
				continue
			}

			p._sendMessage(string(responseBytes)) // Send the response back to the requester
			fmt.Printf("Sent peer list to %s\n", netMsg.From)

		case TYPE_LIST_RESPONSE: // Send the peer list response to the node that tries to connect.

			// Handle list response if needed.
			fmt.Printf("Received peer list from %s\n", netMsg.From)

			var peerList []string
			if err := json.Unmarshal([]byte(netMsg.Content), &peerList); err != nil {
				fmt.Println("Error unmarshalling peer list:", err)
				continue
			}

			// Connect to each peer in the list
			for _, peerDest := range peerList {
				go p.node.Connect(peerDest)
			}

			fmt.Printf("Updated peer list with %d peers from %s\n", len(peerList), netMsg.From)

		case TYPE_IDENTIFY:
			fmt.Printf("Received identity request from %s\n", netMsg.From)
			p.SetNickname(netMsg.From) // Set the nickname of the peer
			pubKey, err := utils.StringToPubKey(netMsg.Content)
			if err != nil {
				fmt.Println("Error converting public key from string:", err)
				continue
			}
			p.PublicKey = pubKey
		default:
			fmt.Println("Unknown message type received:", netMsg.Type)
			continue
		}

	}
}

func (p *Peer) RequestPeerList() error {
	msg := &networkMessage{
		From:    p.node.nickname,
		To:      p.Nickname,
		Type:    TYPE_LIST_REQUEST,
		Content: "",
	}
	data, err := msg.Marshal()
	if err != nil {
		return err
	}
	return p._sendMessage(string(data))
}

func (peer *Peer) SendMessage(msg string) error {
	netMsg := &networkMessage{
		Type:    TYPE_USER_MESSAGE,
		From:    peer.node.nickname,
		To:      peer.Nickname,
		Content: msg,
	}
	data, err := netMsg.Marshal()
	if err != nil {
		return err
	}
	return peer._sendMessage(string(data))
}

func (peer *Peer) SendIdentity() error {
	pubStr, err := utils.PubKeyToString(peer.node.pub)
	if err != nil {
		return err
	}
	netMsg := &networkMessage{
		Type:    TYPE_IDENTIFY,
		From:    peer.node.nickname,
		To:      peer.Nickname,
		Content: pubStr, // Sending the nickname as identity
	}
	data, err := netMsg.Marshal()
	if err != nil {
		return err
	}
	return peer._sendMessage(string(data))
}
