package main

import (
	"bufio"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"log"
	"net"
	"sync"

	db "git.xiloe.fr/PLCS/rrserver/db"
	"git.xiloe.fr/PLCS/rrserver/internal/mcts"
)

var GServer *Server

type Server struct {
	address  string
	listener net.Listener
	clients  []*Client
	// mongoClient *mongo.Client
	mu        sync.Mutex
	packetAck uint32
}

func NewServer(address string) *Server {
	return &Server{
		address:   address,
		clients:   make([]*Client, 0),
		packetAck: 1,
		// mongoClient: c,
	}
}

func (s *Server) start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.address)
	if err != nil {
		return err
	}
	log.Println("TCP server started on:", s.address)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}
		client := NewClient(conn, len(s.clients))
		s.mu.Lock()
		s.clients = append(s.clients, client)
		s.mu.Unlock()

		log.Printf("New connection from: %s, total clients: %d\n", conn.RemoteAddr(), len(s.clients))

		go client.handleConnection()
		go client.processPacket()
	}
}

type Client struct {
	conn       net.Conn
	index      int
	packets    chan *mcts.Packet
	enc        cipher.Stream
	dec        cipher.Stream
	playerName string
}

func NewClient(conn net.Conn, idx int) *Client {
	// TODO: make the channel size configurable
	return &Client{conn: conn,
		packets: make(chan *mcts.Packet, 100),
		index:   idx,
	}
}

func (c *Client) handleConnection() {
	defer func() {
		c.conn.Close()
		close(c.packets)
		GServer.mu.Lock()
		defer GServer.mu.Unlock()
		GServer.clients = append(GServer.clients[:c.index], GServer.clients[c.index+1:]...)
		for i := c.index; i < len(GServer.clients); i++ {
			GServer.clients[i].index--
		}

		log.Printf("Client disconnected: %s, total clients: %d\n", c.conn.RemoteAddr(), len(GServer.clients))
	}()

	reader := bufio.NewReaderSize(c.conn, 0x802)
	weirdPacket := false
	for {
		packet := &mcts.Packet{}
		header := make([]byte, 4)
		_, err := reader.Read(header)
		if err != nil {
			return
		}

		size := binary.LittleEndian.Uint16(header[0:2])
		packetType := binary.BigEndian.Uint16(header[2:4])

		switch packetType {
		case 0x0000, 0x0001:
			// ok
		case 0x0801:
			// ok but send ack
			ack := make([]byte, 8)
			binary.LittleEndian.PutUint32(ack, GServer.packetAck)
			log.Printf("Sending ack: %s\n", hex.EncodeToString(ack))
			_, err = c.conn.Write(ack)
			if err != nil {
				log.Printf("Error sending ack: %v\n", err)
				return
			}
			GServer.packetAck++
		default:
			// Unknown packet, ignore
			continue
		}

		var data []byte
		if size == 0 && (packetType == 0x0000 || packetType == 0x0001 || packetType == 0x0801) {
			log.Printf("Received big packet: size:%d type:%d\n", size, packetType)
			var nextSize uint16
			for {
				// Read 0x7FE chunks until we reach a non-zero chunk and read it
				chunk := make([]byte, 0x7FE)
				_, err = reader.Read(chunk)
				if err != nil {
					return
				}

				size += 0x7FE
				data = append(data, chunk...)

				// Read the next header
				nextHeader := make([]byte, 4)
				_, err = reader.Read(nextHeader)
				if err != nil {
					return
				}

				nextSize = binary.LittleEndian.Uint16(nextHeader[0:2])
				_ = binary.BigEndian.Uint16(nextHeader[2:4])

				if nextSize > 0 {
					// Non-zero chunk, read it and break
					chunk = make([]byte, nextSize)
					_, err = reader.Read(chunk)
					if err != nil {
						return
					}
					size += nextSize
					data = append(data, chunk...)

					log.Printf("Received big packet: size:%d type:%d\n", len(data), packetType)
					break
				}
			}
		} else {
			data = make([]byte, size)
			_, err = reader.Read(data)
			if err != nil {
				return
			}
		}

		packet.Size = size
		packet.Encrypted = packetType
		packet.Data = data

		c.packets <- packet // enqueue packet

		if !weirdPacket {
			weirdPacket = true
			skipBuffer := make([]byte, 346)
			if _, err = reader.Read(skipBuffer); err != nil {
				log.Printf("Error skipping 346 bytes: %v\n", err)
				return
			}
			log.Printf("Skipped 346 bytes after the first packet\n")
		}
	}
}

func (c *Client) processPacket() {
	for packet := range c.packets {
		if (packet.Encrypted == 0x0001 || packet.Encrypted == 0x0801) && len(packet.Data) >= 5 {
			// TODO: Figure out 0x0801 encrypted packets
			if packet.Encrypted == 0x0801 && len(packet.Data) >= 15 {
				packet.Size -= 8
				packet.Data = packet.Data[:len(packet.Data)-8]
			}
			packet.Decrypt(c.dec)
		}

		err := packet.Unmarshal()
		if err != nil {
			log.Println("Error unmarshalling packet:", err)
			continue
		}

		handler, ok := PacketHandlers[packet.FunctionName]
		if !ok {
			log.Printf("[%s] No handler found for function: %s", c.conn.RemoteAddr(), packet.FunctionName)
			continue
		}

		err = handler(packet, c)
		if err != nil {
			log.Println("Error handling packet:", err)
			continue
		}
	}
}

func main() {
	if err := db.Init(); err != nil {
		log.Fatal("Error initializing database:", err)
	}
	log.Println("Connected to MongoDB!")

	err := mcts.LoadFieldsFromFile("./data/fields.dat")
	if err != nil {
		panic(err)
	}
	err = mcts.LoadFunctionsFromFile("./data/functions.dat")
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded %d fields and %d functions\n", len(mcts.Fields), len(mcts.Functions))

	GServer = NewServer("127.0.0.1:9000")
	err = GServer.start()
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
