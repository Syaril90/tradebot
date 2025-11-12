package config

import (
	"encoding/json"
	"os"
)

type MarketData struct {
	Mode                 string `json:"mode"`   // "websocket" | "polling" | "stub"
	Stream               string `json:"stream"` // "ticker" | "trades"
	HeartbeatSecs        int    `json:"heartbeat_secs"`
	ReconnectBackoffSecs int    `json:"reconnect_backoff_secs"`
}

type Thresholds struct {
	DownPctBuy float64 `json:"down_pct_buy"`
	UpPctSell  float64 `json:"up_pct_sell"`
}

type Anchor struct {
	Source      string `json:"source"` // "last_seen" | "startup" | "manual"
	ResetOnFill bool   `json:"reset_on_fill"`
}

type Sizing struct {
	BuyCashRatio   float64 `json:"buy_cash_ratio"`   // 0..1
	SellAssetRatio float64 `json:"sell_asset_ratio"` // 0..1
	MinBuyMYR      float64 `json:"min_buy_myr"`
	MinSellQty     string  `json:"min_sell_qty"`
}

type Execution struct {
	PostOnly        bool `json:"post_only"`
	BidOffsetBps    int  `json:"bid_offset_bps"`
	AskOffsetBps    int  `json:"ask_offset_bps"`
	CancelAfterSecs int  `json:"cancel_after_secs"`
	Reprice         bool `json:"reprice"`
}

type Caps struct {
	PerOrderMYR float64 `json:"per_order_myr"`
	PerDayMYR   float64 `json:"per_day_myr"`
}

type Pair struct {
	Symbol     string     `json:"symbol"`
	Enabled    bool       `json:"enabled"`
	Thresholds Thresholds `json:"thresholds"`
	Anchor     Anchor     `json:"anchor"`
	Sizing     Sizing     `json:"sizing"`
	Execution  Execution  `json:"execution"`
	Caps       Caps       `json:"caps"`
}

type Root struct {
	Version    string     `json:"version"`
	Mode       string     `json:"mode"` // "dry-run" | "live"
	MarketData MarketData `json:"market_data"`
	Pairs      []Pair     `json:"pairs"`
}

func Load(path string) (Root, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Root{}, err
	}
	var cfg Root
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Root{}, err
	}
	return cfg, nil
}
