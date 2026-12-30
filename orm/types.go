// Package orm provides a database-agnostic ORM foundation and schema inspection API.
package orm

import "time"

type FieldType string

const (
	FieldAuto       FieldType = "auto"
	FieldString     FieldType = "string"
	FieldText       FieldType = "text"
	FieldInteger    FieldType = "integer"
	FieldBigInteger FieldType = "big_integer"
	FieldBoolean    FieldType = "boolean"
	FieldFloat      FieldType = "float"
	FieldDecimal    FieldType = "decimal"
	FieldDate       FieldType = "date"
	FieldDateTime   FieldType = "datetime"
	FieldJSON       FieldType = "json"
	FieldUUID       FieldType = "uuid"
	FieldBinary     FieldType = "binary"
)

type Field struct {
	Name          string
	Column        string
	Type          FieldType
	PrimaryKey    bool
	AutoIncrement bool
	Nullable      bool
	Unique        bool
	Indexed       bool
	Size          int
	Precision     int
	Scale         int
	Default       any
}

type RelationType string

const (
	RelationOneToOne   RelationType = "one_to_one"
	RelationManyToOne  RelationType = "many_to_one"
	RelationOneToMany  RelationType = "one_to_many"
	RelationManyToMany RelationType = "many_to_many"
)

type Relation struct {
	Name        string
	Type        RelationType
	Target      string
	Field       string
	Through     string
	RelatedName string
}

type Model struct {
	Name      string
	Table     string
	Schema    string
	Fields    []Field
	Relations []Relation
}

type ColumnInfo struct {
	Name          string
	DatabaseType  string
	Nullable      bool
	PrimaryKey    bool
	AutoIncrement bool
	Unique        bool
	Default       any
	Ordinal       int
}

type IndexInfo struct {
	Name    string
	Columns []string
	Unique  bool
	Primary bool
}

type ForeignKeyInfo struct {
	Name             string
	Column           string
	ReferencedTable  string
	ReferencedColumn string
	OnUpdate         string
	OnDelete         string
}

type TableInfo struct {
	Name        string
	Schema      string
	Columns     []ColumnInfo
	Indexes     []IndexInfo
	ForeignKeys []ForeignKeyInfo
}

type DatabaseInfo struct {
	Dialect     string
	Version     string
	Tables      []TableInfo
	InspectedAt time.Time
}
