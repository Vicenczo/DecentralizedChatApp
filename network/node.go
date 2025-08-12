package network

import (
	"bufio"
	"context"
	"fmt"
	"sync"

	p2pnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/multiformats/go-multiaddr"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	peerstore "github.com/libp2p/go-libp2p/core/peer"
)

type Node struct {
	peers          map[string]*Peer // list of all know peers
	host           host.Host
	priv           crypto.PrivKey
	pub            crypto.PubKey
	nickname       string
	mu             sync.Mutex // Mutex to make operations thread-safe
	messageHandler messageHandler
}

func NewNode(priv crypto.PrivKey, pub crypto.PubKey, nickname string, messageHandler messageHandler) *Node {
	return &Node{
		peers:          make(map[string]*Peer),
		messageHandler: messageHandler,
		mu:             sync.Mutex{},
		host:           nil,
		nickname:       nickname,
		priv:           priv,
		pub:            pub,
	}
}

// Starts a new node and creates a node address.
func (N *Node) Start(ipaddr string, port int) error {
	h, error := libp2p.New(
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/%s/tcp/%d", ipaddr, port)),
		libp2p.Ping(false),
		libp2p.Identity(N.priv),
	)
	if error != nil {
		return error
	}

	h.SetStreamHandler("/chat/1.0.0", N.NewConnectionHandler)
	N.host = h

	return nil
}

/*
	 Creates a full Destination address of a Node and returns it.
		Example: /ip4/172.20.10.8/tcp/8000/p2p/12D3KooWJVcVYzCz43Aw5akTcEFivxkqQWcQXibcVp2GxJ5BJtwN
		peerId: /p2p/12D3KooWJVcVYzCz43Aw5akTcEFivxkqQWcQXibcVp2GxJ5BJtwN
		address of the node: /ip4/172.20.10.8/tcp/8000/

		--> it adds peerId at the end of the node address
*/
func (N *Node) GetDestination() (string, error) {
	peerInfo := peerstore.AddrInfo{
		ID:    N.host.ID(),
		Addrs: N.host.Addrs(),
	}
	addrs, err := peerstore.AddrInfoToP2pAddrs(&peerInfo)
	if err != nil {
		return "", err
	}

	return addrs[0].String(), nil
}

func (N *Node) GetPeerId() string {
	return N.host.ID().String()
}

func (N *Node) GetNickname() string {
	return N.nickname
}

// Triggers when a new Stream is a created (When Node is a Peer)
func (N *Node) NewConnectionHandler(s p2pnetwork.Stream) {
	// Gets remote peer info from the stream
	remotePeer := s.Conn().RemotePeer()
	remoteAddr := s.Conn().RemoteMultiaddr()

	fmt.Printf("New connection from peer ID: %s\n", remotePeer.String())

	// Get the full multiaddr with peer ID
	fullAddr := remoteAddr.Encapsulate(multiaddr.StringCast("/p2p/" + remotePeer.String()))
	fmt.Printf("Full peer address: %s\n", fullAddr.String())

	// Create a peer object and inject it with the 'N.messageHandler'
	peer := NewPeer(fullAddr.String(), remotePeer.String(), N.messageHandler, bufio.NewReadWriter(bufio.NewReader(s), bufio.NewWriter(s)), N)

	// Start a listener thread that listenes for messages.
	go peer.awaitMessages()

	// Add the peer to the peers list
	N.addPeer(peer)
	peer.SendIdentity()
}

func (N *Node) addPeer(peer *Peer) {
	N.mu.Lock() // Lock the mutex to ensure thread safety
	defer N.mu.Unlock()
	N.peers[peer.Nickname] = peer
}

// Removes a Peer from the peer list.
func (N *Node) removePeer(nickname string) {
	N.mu.Lock() // Lock the mutex to ensure thread safety
	defer N.mu.Unlock()
	delete(N.peers, nickname)
}

// GetPeers returns a copy of the current peer list.
func (N *Node) GetPeers() []*Peer {
	N.mu.Lock()
	defer N.mu.Unlock()

	// Return a copy to avoid race conditions
	peersCopy := make([]*Peer, 0, len(N.peers))
	for _, peer := range N.peers {
		peersCopy = append(peersCopy, peer)
	}
	return peersCopy
}

// Connect to a remote Peer and add him in the peer list (When Node is a Node ;D )
func (N *Node) Connect(dest string) (*Peer, error) {
	addr, err := multiaddr.NewMultiaddr(dest)
	if err != nil {
		return nil, err
	}
	peerAddress, err := peerstore.AddrInfoFromP2pAddr(addr)
	if err != nil {
		return nil, err
	}
	if err := N.host.Connect(context.Background(), *peerAddress); err != nil {
		return nil, err
	}

	// Create a stream to trigger the handler on the remote peer
	stream, err := N.host.NewStream(context.Background(), peerAddress.ID, "/chat/1.0.0")
	if err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected and created stream to peer")

	// Extract the remote peer info from the Stream.
	remotePeer := stream.Conn().RemotePeer()
	remoteAddr := stream.Conn().RemoteMultiaddr()

	// Get the full multiaddr with peer ID
	fullAddr := remoteAddr.Encapsulate(multiaddr.StringCast("/p2p/" + remotePeer.String())).String()

	// Create a New Peer and inject it with the 'N.messageHandler'
	peer := NewPeer(fullAddr, remotePeer.String(), N.messageHandler, bufio.NewReadWriter(bufio.NewReader(stream), bufio.NewWriter(stream)), N)

	// Start a listener thread that listens for messages
	go peer.awaitMessages()

	// Add a new Peer
	N.addPeer(peer)
	peer.SendIdentity()

	return peer, nil
}

func (N *Node) GetPeer(nickname string) *Peer {
	N.mu.Lock()
	defer N.mu.Unlock()
	if peer, exists := N.peers[nickname]; exists {
		return peer
	}
	return nil // Return nil if the peer is not found
}

func (N *Node) GetPeersMap() map[string]*Peer {
	N.mu.Lock()
	defer N.mu.Unlock()
	return N.peers
}
