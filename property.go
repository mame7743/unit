package unit

import "github.com/mame7743/unit/internal/property"

// Property は物性の定義。次元が資料の値と一致するかを検証するために使う。
type Property = property.Property

// Properties は物性の対応表のコピーを返す。
func Properties() []Property { return property.All() }

// LookupProperty はキーで物性を引く。大文字・小文字は区別する。
func LookupProperty(key string) (Property, bool) { return property.Lookup(key) }
