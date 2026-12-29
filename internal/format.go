package internal

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
)

type jsonFormat = map[string]interface{}

func ToJsonFormat(k string, v string) string {
	ieRaw := jsonFormat{k: v}

	ieJson, _ := json.Marshal(ieRaw)
	return string(ieJson)
}

func ToXmlFormat(k string, v string) string {
	var buf bytes.Buffer
	start := xml.StartElement{Name: xml.Name{Local: k}}
	xml.NewEncoder(&buf).EncodeElement(v, start)
	return buf.String()
}
