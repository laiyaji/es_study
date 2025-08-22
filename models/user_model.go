package models

import "encoding/json"

// UserModel represents a user document with optimized field mappings
type UserModel struct {
	ID        uint   `json:"id"`
	UserName  string `json:"user_name"`
	NickName  string `json:"nick_name"`
	CreatedAt string `json:"created_at"`
	Title     string `json:"title"`
}

// Index returns the Elasticsearch index name
func (UserModel) Index() string {
	return "user_index"
}

// Mapping returns optimized Elasticsearch mapping with performance considerations
func (UserModel) Mapping() string {
	return `
{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 0,
    "refresh_interval": "30s",
    "index": {
      "max_result_window": 50000
    }
  },
  "mappings": {
    "properties": {
      "id": {
        "type": "long"
      },
      "user_name": { 
        "type": "keyword",
        "store": true
      },
      "nick_name": { 
        "type": "text",
        "analyzer": "standard",
        "fields": {
          "keyword": {
            "type": "keyword",
            "ignore_above": 256
          }
        }
      },
      "title": {
        "type": "text",
        "analyzer": "standard",
        "fields": {
          "keyword": {
            "type": "keyword",
            "ignore_above": 256
          }
        }
      },
      "created_at": {
        "type": "date",
        "format": "yyyy-MM-dd HH:mm:ss||yyyy-MM-dd||epoch_millis"
      }
    }
  }
}
`
}

// ToJSON converts the model to JSON bytes efficiently
func (u UserModel) ToJSON() ([]byte, error) {
	return json.Marshal(u)
}

// FromJSON populates the model from JSON bytes
func (u *UserModel) FromJSON(data []byte) error {
	return json.Unmarshal(data, u)
}
