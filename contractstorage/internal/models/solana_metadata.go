package models

import (
	"encoding/json"
	"fmt"
	"time"
)

// SolanaTokenMetadata представляет метаданные токена на блокчейне Solana
type SolanaTokenMetadata struct {
	Key                 uint8     `json:"key"`
	UpdateAuthority     string    `json:"update_authority"`
	Mint                string    `json:"mint"`
	Data                TokenMetadataData `json:"data"`
	PrimarySaleHappened bool      `json:"primary_sale_happened"`
	IsMutable           bool      `json:"is_mutable"`
}

// TokenMetadataData содержит основные данные метаданных токена
type TokenMetadataData struct {
	Name                 string    `json:"name"`
	Symbol               string    `json:"symbol"`
	URI                  string    `json:"uri"`
	SellerFeeBasisPoints uint16    `json:"seller_fee_basis_points"`
	Creators             []Creator `json:"creators"`
}

// Creator представляет создателя токена
type Creator struct {
	Address  string `json:"address"`
	Verified bool   `json:"verified"`
	Share    uint8  `json:"share"`
}

// MetaplexMetadata представляет JSON метаданные Metaplex
type MetaplexMetadata struct {
	Name            string                 `json:"name"`
	Symbol          string                 `json:"symbol"`
	Description     string                 `json:"description"`
	Image           string                 `json:"image"`
	ExternalURL     string                 `json:"external_url"`
	AnimationURL    string                 `json:"animation_url"`
	Attributes      []MetaplexAttribute    `json:"attributes"`
	Properties      MetaplexProperties     `json:"properties"`
	Collection      *MetaplexCollection    `json:"collection,omitempty"`
}

// MetaplexAttribute представляет атрибут NFT
type MetaplexAttribute struct {
	TraitType string      `json:"trait_type"`
	Value     interface{} `json:"value"`
}

// MetaplexProperties дополнительные свойства NFT
type MetaplexProperties struct {
	Files    []MetaplexFile `json:"files"`
	Category string         `json:"category"`
	Creators []Creator      `json:"creators"`
}

// MetaplexFile представляет файл в метаданных
type MetaplexFile struct {
	URI  string `json:"uri"`
	Type string `json:"type"`
}

// MetaplexCollection информация о коллекции NFT
type MetaplexCollection struct {
	Name   string `json:"name"`
	Family string `json:"family"`
}

// UnmarshalJSON обрабатывает разные форматы collection field
func (c *MetaplexCollection) UnmarshalJSON(data []byte) error {
	// Пытаемся распарсить как объект
	type Alias MetaplexCollection
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(c),
	}
	
	if err := json.Unmarshal(data, &aux); err == nil {
		return nil
	}
	
	// Если не получилось как объект, пытаемся как строку
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		c.Name = str
		c.Family = ""
		return nil
	}
	
	return fmt.Errorf("cannot unmarshal collection field")
}

// TokenImageCache кеш изображений токенов
type TokenImageCache struct {
	Address     string    `json:"address"`
	ImageURL    string    `json:"image_url"`
	MetadataURI string    `json:"metadata_uri"`
	CachedAt    time.Time `json:"cached_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}