package orm

import (
 "context"
 "database/sql"
 "fmt"
 "sort"
 "time"
)

type Inspector struct { db *sql.DB; dialect Dialect }
func NewInspector(db *sql.DB,dialect Dialect)(*Inspector,error) {
 if db==nil { return nil,fmt.Errorf("database connection is required") }
 if dialect==nil { return nil,fmt.Errorf("database dialect is required") }
 return &Inspector{db:db,dialect:dialect},nil
}
func (i *Inspector) Dialect() Dialect { return i.dialect }

// InspectTables returns normalized table metadata. Dialect-specific catalog
// queries are isolated here so callers consume one stable schema representation.
func (i *Inspector) InspectTables(ctx context.Context,schema string)([]TableInfo,error) {
 var tables []TableInfo
 var err error
 switch i.dialect.Name() {
 case "postgres": tables,err=i.inspectPostgres(ctx,schema)
 case "mysql": tables,err=i.inspectMySQL(ctx,schema)
 case "sqlite": tables,err=i.inspectSQLite(ctx)
 default: return nil,fmt.Errorf("schema inspection is not supported for dialect %q",i.dialect.Name())
 }
 if err!=nil{return nil,err}
 sort.Slice(tables,func(a,b int)bool{return tables[a].Name<tables[b].Name})
 return tables,nil
}
func (i *Inspector) inspectPostgres(ctx context.Context,schema string)([]TableInfo,error) {
 if schema=="" { schema="public" }
 rows,err:=i.db.QueryContext(ctx,`SELECT table_name FROM information_schema.tables WHERE table_schema=$1 AND table_type='BASE TABLE' ORDER BY table_name`,schema)
 if err!=nil{return nil,fmt.Errorf("list postgres tables: %w",err)}
 defer rows.Close(); var out []TableInfo
 for rows.Next(){var name string;if err:=rows.Scan(&name);err!=nil{return nil,err};t:=TableInfo{Name:name,Schema:schema}
  cols,e:=i.db.QueryContext(ctx,`SELECT column_name,data_type,is_nullable,column_default,ordinal_position FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position`,schema,name);if e!=nil{return nil,e}
  for cols.Next(){var c ColumnInfo;var nullable string;var def sql.NullString;if e=cols.Scan(&c.Name,&c.DatabaseType,&nullable,&def,&c.Ordinal);e!=nil{cols.Close();return nil,e};c.Nullable=nullable=="YES";if def.Valid{c.Default=def.String};t.Columns=append(t.Columns,c)}
  if e=cols.Err();e!=nil{cols.Close();return nil,e};cols.Close();out=append(out,t)
 }
 if err=rows.Err();err!=nil{return nil,err};return out,nil
}
func (i *Inspector) inspectMySQL(ctx context.Context,schema string)([]TableInfo,error) {
 if schema=="" { if err:=i.db.QueryRowContext(ctx,"SELECT DATABASE()").Scan(&schema);err!=nil{return nil,err} }
 rows,err:=i.db.QueryContext(ctx,`SELECT table_name FROM information_schema.tables WHERE table_schema=? AND table_type='BASE TABLE' ORDER BY table_name`,schema);if err!=nil{return nil,err};defer rows.Close()
 var out []TableInfo
 for rows.Next(){var name string;if err:=rows.Scan(&name);err!=nil{return nil,err};t:=TableInfo{Name:name,Schema:schema}
  cols,e:=i.db.QueryContext(ctx,`SELECT column_name,column_type,is_nullable,column_key,extra,column_default,ordinal_position FROM information_schema.columns WHERE table_schema=? AND table_name=? ORDER BY ordinal_position`,schema,name);if e!=nil{return nil,e}
  for cols.Next(){var c ColumnInfo;var nullable,key,extra string;var def sql.NullString;if e=cols.Scan(&c.Name,&c.DatabaseType,&nullable,&key,&extra,&def,&c.Ordinal);e!=nil{cols.Close();return nil,e};c.Nullable=nullable=="YES";c.PrimaryKey=key=="PRI";c.AutoIncrement=extra=="auto_increment";if def.Valid{c.Default=def.String};t.Columns=append(t.Columns,c)}
  if e=cols.Err();e!=nil{cols.Close();return nil,e};cols.Close();out=append(out,t)
 }
 if err=rows.Err();err!=nil{return nil,err};return out,nil
}
func (i *Inspector) inspectSQLite(ctx context.Context)([]TableInfo,error) {
 rows,err:=i.db.QueryContext(ctx,`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`);if err!=nil{return nil,err};defer rows.Close()
 var out []TableInfo
 for rows.Next(){var name string;if err:=rows.Scan(&name);err!=nil{return nil,err};t:=TableInfo{Name:name,Schema:"main"}
  q:= "PRAGMA table_info("+i.dialect.QuoteIdentifier(name)+")";cols,e:=i.db.QueryContext(ctx,q);if e!=nil{return nil,e}
  for cols.Next(){var cid int;var c ColumnInfo;var notnull,pk int;var def sql.NullString;if e=cols.Scan(&cid,&c.Name,&c.DatabaseType,&notnull,&def,&pk);e!=nil{cols.Close();return nil,e};c.Ordinal=cid+1;c.Nullable=notnull==0;c.PrimaryKey=pk>0;if def.Valid{c.Default=def.String};t.Columns=append(t.Columns,c)}
  if e=cols.Err();e!=nil{cols.Close();return nil,e};cols.Close();out=append(out,t)
 }
 if err=rows.Err();err!=nil{return nil,err};return out,nil
}

func (i *Inspector) Inspect(ctx context.Context,schema string)(DatabaseInfo,error) {
 tables,err:=i.InspectTables(ctx,schema);if err!=nil{return DatabaseInfo{},err}
 return DatabaseInfo{Dialect:i.dialect.Name(),Tables:tables,InspectedAt:time.Now().UTC()},nil
}
