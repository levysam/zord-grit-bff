package generator

import (
	"fmt"
	"os"
	"strings"

	"github.com/pingcap/tidb/parser"
	"github.com/pingcap/tidb/parser/ast"
	_ "github.com/pingcap/tidb/parser/test_driver"
)

func (cg *CodeGenerator) ReadFromSql(sqlPath string) {
	content, err := os.ReadFile(sqlPath)
	if err != nil {
		fmt.Println("Error reading SQL file:", err)
		return
	}

	data, err := cg.parseSQL(string(content))
	if err != nil {
		fmt.Println("Error parsing SQL:", err)
		return
	}

	validateErr := cg.validateFiles(data.DomainPascal)
	if validateErr != nil {
		fmt.Println("Validation error:", validateErr)
		return
	}

	stubs := GetStubsConfig(cg.Logger, cg.config, cg.domainType)
	replacers := cg.prepareReplacers(data)
	cg.GenerateFilesFromStubs(stubs, replacers)
}

type SqlData struct {
	TableName    string
	DomainPascal string
	PKColumn     string
	PKField      string
	PKType       string
	Fields       []SqlField
}

type SqlField struct {
	Name   string
	Column string
	Type   string
	IsPK   bool
}

func (cg *CodeGenerator) parseSQL(ddl string) (*SqlData, error) {
	p := parser.New()
	stmtNodes, _, err := p.Parse(ddl, "", "")
	if err != nil {
		return nil, err
	}

	var createTable *ast.CreateTableStmt
	for _, node := range stmtNodes {
		if n, ok := node.(*ast.CreateTableStmt); ok {
			createTable = n
			break
		}
	}

	if createTable == nil {
		return nil, fmt.Errorf("no CREATE TABLE statement found")
	}

	tableName := createTable.Table.Name.String()
	data := &SqlData{
		TableName:    tableName,
		DomainPascal: PascalCase(tableName),
	}

	for _, col := range createTable.Cols {
		colName := col.Name.Name.String()
		sqlType := col.Tp.String()

		var goType string
		sqlType = strings.ToUpper(sqlType)
		switch {
		case strings.Contains(sqlType, "CHAR"), strings.Contains(sqlType, "TEXT"), strings.Contains(sqlType, "VARCHAR"), strings.Contains(sqlType, "ENUM"), strings.Contains(sqlType, "JSON"):
			goType = "string"
		case strings.Contains(sqlType, "TINYINT"), strings.Contains(sqlType, "INT"), strings.Contains(sqlType, "BIGINT"):
			goType = "int64"
		case strings.Contains(sqlType, "DATETIME"), strings.Contains(sqlType, "TIMESTAMP"):
			goType = "string"
		default:
			goType = "string"
		}

		field := SqlField{
			Name:   PascalCase(colName),
			Column: colName,
			Type:   goType,
		}

		for _, option := range col.Options {
			if option.Tp == ast.ColumnOptionPrimaryKey {
				field.IsPK = true
				data.PKColumn = colName
				data.PKField = field.Name
				data.PKType = field.Type
			}
		}

		data.Fields = append(data.Fields, field)
	}

	if data.PKColumn == "" {
		for _, constraint := range createTable.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey {
				if len(constraint.Keys) > 0 {
					pkColName := constraint.Keys[0].Column.Name.String()
					data.PKColumn = pkColName
					for i, field := range data.Fields {
						if field.Column == pkColName {
							data.Fields[i].IsPK = true
							data.PKField = field.Name
							data.PKType = field.Type
							break
						}
					}
				}
			}
		}
	}

	if data.PKField == "" && len(data.Fields) > 0 {
		data.PKField = data.Fields[0].Name
		data.PKColumn = data.Fields[0].Column
		data.PKType = data.Fields[0].Type
		data.Fields[0].IsPK = true
	}

	return data, nil
}

func (cg *CodeGenerator) prepareReplacers(data *SqlData) map[string]string {
	replacers := GetReplacersConfig(cg.config, cg.domainType, []string{data.TableName})

	domainStruct := "type " + data.DomainPascal + " struct {\n"
	for _, f := range data.Fields {
		domainStruct += fmt.Sprintf("\t%s %s `json:\"%s\"`\n", f.Name, f.Type, f.Column)
	}
	domainStruct += "\tclient string\n\tfilters *filters.Filters\n}"

	dataStruct := ""
	for _, f := range data.Fields {
		if f.IsPK {
			continue
		}
		dataStruct += fmt.Sprintf("\t%s %s `json:\"%s\"`\n", f.Name, f.Type, f.Column)
	}

	attributions := ""
	for _, f := range data.Fields {
		if f.IsPK {
			continue
		}
		attributions += fmt.Sprintf("\tdomain.%s = data.%s\n", f.Name, f.Name)
	}

	replacers["{{domainType}}"] = domainStruct
	replacers["{{dataType}}"] = dataStruct
	replacers["{{pkDbName}}"] = data.PKColumn
	replacers["{{pkName}}"] = data.PKField
	replacers["{{pkType}}"] = fmt.Sprintf("%s %s `param:\"id\"`", data.PKField, data.PKType)
	replacers["{{createServiceData}}"] = attributions
	replacers["{{editServiceData}}"] = attributions
	replacers["{{idVar}}"] = fmt.Sprintf("domain.%s = s.idCreator.Create()", data.PKField)

	replacers["{{tableName}}"] = data.TableName

	if *cg.needImportTime {
		replacers["{{optionalImports}}"] = "\"time\""
	}

	return replacers
}
