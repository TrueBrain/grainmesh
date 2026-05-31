package cluster

import "encoding/json"

type Metadata struct {
	NodePort string   `json:"node_port"`
	AppTypes []string `json:"app_types"`
}

func (d *Metadata) NodeMeta(limit int) []byte {
	m := Metadata{
		NodePort: d.NodePort,
		AppTypes: d.AppTypes,
	}
	b, _ := json.Marshal(m)
	return b
}

func (d *Metadata) NotifyMsg(b []byte) {
}

func (d *Metadata) GetBroadcasts(overhead, limit int) [][]byte {
	return nil
}

func (d *Metadata) LocalState(join bool) []byte {
	return nil
}

func (d *Metadata) MergeRemoteState(buf []byte, join bool) {
}

// DecodeMetadata decodes the raw metadata bytes.
func DecodeMetadata(data []byte) (Metadata, error) {
	var m Metadata
	if len(data) == 0 {
		return m, nil
	}
	err := json.Unmarshal(data, &m)
	return m, err
}
