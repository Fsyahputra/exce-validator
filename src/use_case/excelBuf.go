package usecase

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"

	"github.com/xuri/excelize/v2"
)

type ExcelBuff struct {
	buff  *bytes.Buffer
	Excel *excelize.File
}

func NewExcelBuffer(Excel *excelize.File, Buff *bytes.Buffer) (*ExcelBuff, error) {
	if Excel == nil && Buff == nil {
		return nil, errors.New("Buffer and Excel file should not nil")
	}

	if Excel != nil && Buff != nil {
		xcl := ExcelBuff{
			buff:  Buff,
			Excel: Excel,
		}

		if err := xcl.checkSame(); err != nil {
			return nil, err
		}
	}

	if Excel != nil {
		excel := ExcelBuff{
			buff:  nil,
			Excel: Excel,
		}

		err := excel.ChangeExcelToBuffer()
		if err != nil {
			return nil, err
		}

		return &excel, nil
	}

	if Buff != nil {
		buf := ExcelBuff{
			buff:  Buff,
			Excel: nil,
		}
		if err := buf.ChangeBufferToExcel(); err != nil {
			return nil, err
		}
		return &buf, nil
	}

	return nil, nil
}

func (eb *ExcelBuff) checkSame() error {
	sheetNames := eb.Excel.GetSheetList()
	bufXcl, err := excelize.OpenReader(eb.buff)
	if err != nil {
		return err
	}
	for _, sheet := range sheetNames {
		bfRows, err := bufXcl.GetRows(sheet)
		xclRows, err := eb.Excel.GetRows(sheet)
		if err != nil {
			return err
		}

		if !reflect.DeepEqual(bfRows, xclRows) {
			return errors.New("buffer and excel does not match")
		}
	}
	return nil
}

func (eb *ExcelBuff) checkExcel() error {
	if eb.Excel == nil {
		return errors.New("nil excel")
	}
	return nil
}
func (eb *ExcelBuff) ChangeBufferToExcel() error {
	if eb.buff == nil {
		return errors.New("nil Buffer")
	}
	f, err := excelize.OpenReader(bytes.NewReader(eb.buff.Bytes()))
	if err != nil {
		return err
	}
	eb.Excel = f
	return nil
}

func (eb *ExcelBuff) ChangeExcelToBuffer() error {
	if err := eb.checkExcel(); err != nil {
		return err
	}
	buff, err := eb.Excel.WriteToBuffer()
	if err != nil {
		return err
	}
	eb.buff = buff
	return nil
}

func (eb *ExcelBuff) GetCollumnName() ([]string, error) {
	if err := eb.checkExcel(); err != nil {
		return []string{}, nil
	}
	sheetName := eb.Excel.GetSheetName(0)
	rows, err := eb.Excel.GetRows(sheetName)
	if err != nil {
		return []string{}, nil
	}
	headerRow := rows[0]
	return headerRow, nil
}

func (eb *ExcelBuff) GetCabangList() ([]string, error) {
	if err := eb.checkExcel(); err != nil {
		return []string{}, nil
	}
	headerRow, err := eb.GetCollumnName()
	if err != nil {
		return []string{}, nil
	}
	cabangExist := false
	cabangIdx := -1
	for idx, rowVal := range headerRow {
		if rowVal == "cabang" {
			cabangExist = true
			cabangIdx = idx
			break
		}
	}
	if !cabangExist {
		return []string{}, errors.New("invalid header")
	}
	sheetName := eb.Excel.GetSheetName(0)
	cols, err := eb.Excel.GetCols(sheetName)
	if err != nil {
		return []string{}, err
	}
	return cols[cabangIdx][1:], nil
}

func (eb *ExcelBuff) CreateTemplate(cabang []string) (*bytes.Buffer, error) {
	newBuf := bytes.NewBuffer(nil)
	if _, err := newBuf.Write(eb.buff.Bytes()); err != nil {
		return nil, fmt.Errorf("gagal copy buffer: %w", err)
	}

	newExcel, err := excelize.OpenReader(newBuf)
	if err != nil {
		return nil, fmt.Errorf("gagal buka excel dari buffer: %w", err)
	}
	cols := "Q"
	startRow := 3
	sheetName := newExcel.GetSheetName(0)

	headerCell := fmt.Sprintf("%s%d", cols, startRow)
	if err := newExcel.SetCellStr(sheetName, headerCell, "Mohon Masukan Hanya Cabang Yang ada dibawah ini"); err != nil {
		return nil, fmt.Errorf("gagal set header cell: %w", err)
	}

	for i, cab := range cabang {
		row := startRow + 1 + i
		cell := fmt.Sprintf("%s%d", cols, row)
		if err := newExcel.SetCellStr(sheetName, cell, cab); err != nil {
			return nil, fmt.Errorf("gagal set cell cabang di %s: %w", cell, err)
		}
	}
	outBuf, err := newExcel.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("gagal write excel ke buffer: %w", err)
	}
	return outBuf, nil
}

func (eb *ExcelBuff) Close() error {
	return eb.Excel.Close()
}
