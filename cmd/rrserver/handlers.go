package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"time"

	db "git.xiloe.fr/PLCS/rrserver/db"
	"git.xiloe.fr/PLCS/rrserver/internal/mcts"
	"git.xiloe.fr/PLCS/rrserver/internal/salsa20"
)

var PacketHandlers = map[string]func(*mcts.Packet, *Client) error{
	"HELLO":                 handleHello,
	"PING":                  handlePing,
	"PLAYER_SVC_USER_LOGIN": handlePlayerLogin,
	"CHAT_MESSAGE":          handleChatMessage,
}

func handleHello(p *mcts.Packet, c *Client) error {
	keyEntry, keyExists := p.Entries["KEY"]
	ivEntry, ivExists := p.Entries["IV"]
	if !keyExists || !ivExists || keyEntry == nil || ivEntry == nil {
		return fmt.Errorf("missing or invalid KEY or IV entry in HELLO packet")
	}

	var key [32]byte
	var iv [8]byte
	copy(key[:], keyEntry.Value.([]byte))
	copy(iv[:], ivEntry.Value.([]byte))

	c.enc = salsa20.New(&key, iv[:])
	c.dec = salsa20.New(&key, iv[:])
	fmt.Printf("Received HELLO packet, key: %s, iv: %s\n", hex.EncodeToString(key[:]), hex.EncodeToString(iv[:]))

	packet := &mcts.Packet{
		Encrypted:    1,
		FunctionName: "HELLO",
		Entries: map[string]*mcts.Entry{
			"OPERATION": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"GAME_VERSION_RAW": {
				Type:  mcts.Long,
				Value: 133270798336, // TODO: Figure out what this is (in the LANG file?), is it even useful ? prob not
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	return nil
}

func handlePing(p *mcts.Packet, c *Client) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PING",
		Entries: map[string]*mcts.Entry{
			"START_TIME": {
				Type:  mcts.Int,
				Value: time.Now().Unix(),
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	return nil
}

func handlePlayerLogin(p *mcts.Packet, c *Client) error {
	// str, err := p.Entries["PORTAL_IDENTITY"].ReadString()
	// if err != nil {
	// 	return err
	// }
	// fmt.Println("Received a login request for:", str)
	// c.playerName = str

	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "PLAYER_SVC_USER_LOGIN_RESPONSE",
		Entries: map[string]*mcts.Entry{
			"SUCCESS": {
				Type:  mcts.Byte,
				Value: 1,
			},
			"COIN": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"CREDIT_VALUE": {
				Type:  mcts.Int,
				Value: 69420,
			},
			"DATA_SET_CURRENCY": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"CURRENCY_TYPE_VALUE_ID": {
									Type:  mcts.Int,
									Value: 17193,
								},
								"CURRENCY_LEVEL": {
									Type:  mcts.Int,
									Value: 0,
								},
								"CURRENCY_VALUE": {
									Type:  mcts.Int,
									Value: 69420,
								},
							},
						},
					},
				},
			},
			"DATA_SET_JSON": {
				Type: mcts.DataSet,
				DataSet: mcts.RowSet{
					Rows: []mcts.Row{
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "landingpanel",
								},
							},
						},
						{
							Entries: map[string]*mcts.Entry{
								"NAME": {
									Type:  mcts.String,
									Value: "patchnotes",
								},
							},
						},
					},
				},
			},
			"GAME_BITS": {
				Type:  mcts.Long,
				Value: 51560915980,
			},
			"JSON_CONFIG_URL": {
				Type:  mcts.String,
				Value: "",
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	// TODO: figure out system messages?
	if err := chatMessageId(c, 1, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 2, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 3, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 4, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 5, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 6, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 7, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 8, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 9, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 10, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 11, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 12, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 13, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 14, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 16, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 17, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 18, 1000042183); err != nil {
		return err
	}
	if err := chatMessageId(c, 19, 1000042183); err != nil {
		return err
	}

	return nil
}

func handleChatMessage(p *mcts.Packet, c *Client) error {
	chatType := p.Entries["CHAT_CH_TYPE"].Value
	message, err := p.Entries["MESSAGE"].ReadString()
	if err != nil {
		return err
	}

	if message == "!getmaps" {
		maps, err := db.Mongo.GetMaps()
		if err != nil {
			return err
		}

		var msg string
		for _, m := range maps {
			msg += fmt.Sprintf("Name: %s\n", m.MAP_FILENAME)
		}

		packet := &mcts.Packet{
			Encrypted:    0x1,
			FunctionName: "SHOW_MESSAGE",
			Entries: map[string]*mcts.Entry{
				"MESSAGE": {
					Type:  mcts.String,
					Value: msg,
					UTF32: true,
				},
			},
		}

		data, err := packet.Marshal()
		if err != nil {
			return err
		}

		packet.Data = data
		err = packet.Send(c.conn, c.enc)
		if err != nil {
			return err
		}

		return nil
	}

	if err := chatMessage(c, int(chatType.(uint8)), message); err != nil {
		return err
	}

	return nil
}

func chatMessageId(c *Client, channel int, msgid int) error {
	packet := &mcts.Packet{
		Encrypted:    0x1,
		FunctionName: "CHAT_MESSAGE",
		Entries: map[string]*mcts.Entry{
			"CHAT_CH_TYPE": {
				Type:  mcts.Int,
				Value: channel,
			},
			"MSG_ID": {
				Type:  mcts.Int,
				Value: msgid,
			},
		},
	}

	data, err := packet.Marshal()
	if err != nil {
		return err
	}

	packet.Data = data
	err = packet.Send(c.conn, c.enc)
	if err != nil {
		return err
	}

	return nil
}

func chatMessage(c *Client, channel int, message string) error {
	// TODO: this is a test
	log.Printf("Sending message '%s' on channel '%d' to all clients (%d)\n", message, channel, len(GServer.clients))
	for _, client := range GServer.clients {
		packet := &mcts.Packet{
			Encrypted:    0x1,
			FunctionName: "CHAT_MESSAGE",
			Entries: map[string]*mcts.Entry{
				"CHAT_CH_TYPE": {
					Type:  mcts.Int,
					Value: channel,
				},
				"LANG_ID": {
					Type:  mcts.Int,
					Value: 1,
				},
				"MESSAGE": {
					Type:  mcts.String,
					Value: c.playerName + ": " + message,
					UTF32: true,
				},
			},
		}

		data, err := packet.Marshal()
		if err != nil {
			return err
		}

		packet.Data = data

		err = packet.Send(client.conn, client.enc)
		if err != nil {
			return err
		}
	}

	return nil
}
