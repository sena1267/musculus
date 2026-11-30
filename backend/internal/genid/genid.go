// Package genid はエンティティの ID（主キー）を生成します。
//
// ID は UUID v7 の文字列表現です。v7 は先頭にタイムスタンプを含み生成順に並ぶため、
// 主キーのインデックスに対して挿入効率が良くなります。
// uuid パッケージを直接使えるのはこのパッケージだけです（.golangci.yaml の depguard で強制）。
package genid

import "uuid"

// New は新しい ID を生成します。
func New() string {
	return uuid.NewV7().String()
}
