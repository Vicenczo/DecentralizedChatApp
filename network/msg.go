package network

import "encoding/json"

const (
	TYPE_USER_MESSAGE = iota
	TYPE_LIST_REQUEST
	TYPE_LIST_RESPONSE
	TYPE_IDENTIFY
)

type networkMessage struct {
	Type    int    `json:"type"`
	From    string `json:"from"`
	To      string `json:"to"`
	Content string `json:"content"`
}

func UnmarshalNetworkMessage(data []byte) (*networkMessage, error) {
	var msg networkMessage
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (msg *networkMessage) Marshal() ([]byte, error) {
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	return data, nil
}
