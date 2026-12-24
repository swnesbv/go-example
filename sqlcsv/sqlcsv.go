package sqlcsv

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func WriteFile(csvFileName string, rows pgx.Rows) error {
	return NewConverter(rows).WriteFile(csvFileName)
}

func WriteString(rows pgx.Rows) (string, error) {
	return NewConverter(rows).WriteString()
}

func Write(writer io.Writer, rows pgx.Rows) error {
	return NewConverter(rows).Write(writer)
}

type CsvRowPostProcessorFunc func(row []string, columnTypes []pgconn.FieldDescription) (outputRow bool, processedRow []string)

type Converter struct {
	Headers          []string
	WriteHeaders     bool
	TimeFormat       string
	Delimiter        rune
	rows             pgx.Rows
	rowPostProcessor CsvRowPostProcessorFunc
}

func (c *Converter) SetRowPostProcessor(processor CsvRowPostProcessorFunc) {
	c.rowPostProcessor = processor
}

func (c Converter) String() string {
	s, err := c.WriteString()
	if err != nil {
		return ""
	}
	return s
}

func (c Converter) WriteString() (string, error) {
	buffer := bytes.Buffer{}
	err := c.Write(&buffer)
	return buffer.String(), err
}

func (c Converter) WriteFile(csvFileName string) error {
	f, err := os.Create(csvFileName)
	if err != nil {
		return err
	}
	if err := c.Write(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func (c Converter) Write(writer io.Writer) error {
	rows := c.rows
	defer rows.Close()
	csvWriter := csv.NewWriter(writer)
	if c.Delimiter != '\x00' {
		csvWriter.Comma = c.Delimiter
	}

	columns := rows.FieldDescriptions()

	if c.WriteHeaders {
		headers := c.Headers
		if len(headers) == 0 {
			headers = make([]string, len(columns))
			for i, col := range columns {
				headers[i] = col.Name
			}
		}
		if err := csvWriter.Write(headers); err != nil {
			return err
		}
	}

	count := len(columns)
	values := make([]any, count)
	valPointers := make([]any, count)
	for i := range values {
		valPointers[i] = &values[i]
	}

	for rows.Next() {
		row := make([]string, count)
		if err := rows.Scan(valPointers...); err != nil {
			return err
		}
		for i, column := range columns {
			if b, ok := values[i].([]byte); ok {
				if column.DataTypeOID == pgtype.UUIDOID {
					v, err := uuid.FromBytes(b)
					if err != nil {
						return err
					}
					row[i] = v.String()
				} else {
					row[i] = string(b)
				}
				continue
			}
			value := values[i]
			if c.TimeFormat != "" {
				if tv, ok := value.(time.Time); ok {
					value = tv.Format(c.TimeFormat)
				}
			}
			if value == nil {
				row[i] = ""
			} else {
				row[i] = fmt.Sprintf("%v", value)
			}
		}

		writeRow := true
		if c.rowPostProcessor != nil {
			writeRow, row = c.rowPostProcessor(row, columns)
		}
		if writeRow {
			if err := csvWriter.Write(row); err != nil {
				return err
			}
		}
	}

	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil { // раньше не проверялось
		return err
	}
	return rows.Err()
}

func NewConverter(rows pgx.Rows) *Converter {
	return &Converter{rows: rows, WriteHeaders: true, Delimiter: ','}
}