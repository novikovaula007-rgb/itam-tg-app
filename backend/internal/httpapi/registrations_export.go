package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (s *server) exportAdminRegistrations(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, attendees, ok := s.loadAdminRegistrations(w, id)
	if !ok {
		return
	}
	var workbook bytes.Buffer
	if err := writeRegistrationsWorkbook(&workbook, item, attendees); err != nil {
		slog.Error("export registrants", "activity", id, "error", err)
		fail(w, http.StatusInternalServerError, "Не удалось создать файл Excel.")
		return
	}
	filename := "participants-" + id + ".xlsx"
	if r.Method == http.MethodPost {
		s.sendRegistrationWorkbook(w, r, id, filename, workbook.Bytes())
		return
	}
	w.Header().Set("Content-Type", xlsxContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(workbook.Bytes())
}

func (s *server) sendRegistrationWorkbook(w http.ResponseWriter, r *http.Request, id, filename string, workbook []byte) {
	adminID, err := s.userID(r)
	if err != nil || adminID <= 0 {
		fail(w, http.StatusUnauthorized, "Сеанс истёк. Откройте приложение снова в Telegram.")
		return
	}
	if s.config.SendTelegramDocument == nil {
		fail(w, http.StatusServiceUnavailable, "Отправка файлов в Telegram временно недоступна.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := s.config.SendTelegramDocument(ctx, adminID, filename, workbook); err != nil {
		slog.Warn("send admin registration workbook", "activity", id, "error", err)
		fail(w, http.StatusBadGateway, "Не удалось отправить Excel. Проверьте, что бот разблокирован, отправьте ему /start и попробуйте снова.")
		return
	}
	reply(w, http.StatusOK, map[string]string{"filename": filename})
}

func writeRegistrationsWorkbook(dst io.Writer, item activity.Activity, attendees []attendee) error {
	book := zip.NewWriter(dst)
	parts := []struct{ name, content string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>
</Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets><sheet name="Участники" sheetId="1" r:id="rId1"/></sheets>
</workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`},
		{"xl/styles.xml", `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="14"/><name val="Calibri"/></font></fonts>
  <fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>
  <borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
  <cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
  <cellXfs count="2">
    <xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
    <xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1" applyAlignment="1"><alignment wrapText="1" vertical="center"/></xf>
  </cellXfs>
  <cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>
</styleSheet>`},
	}
	for _, part := range parts {
		entry, err := book.Create(part.name)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(entry, xml.Header+part.content); err != nil {
			return err
		}
	}

	sheet, err := book.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(sheet, xml.Header+`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <cols><col min="1" max="1" width="38" customWidth="1"/><col min="2" max="3" width="23" customWidth="1"/></cols>
  <sheetData><row r="1" ht="60" customHeight="1"><c r="A1" s="1" t="inlineStr"><is><t xml:space="preserve">`); err != nil {
		return err
	}
	kind := "Событие"
	if item.Kind == "course" {
		kind = "Курс"
	}
	if err := xml.EscapeText(sheet, []byte(kind+" · "+item.Title)); err != nil {
		return err
	}
	if _, err := io.WriteString(sheet, "</t></is></c></row>"); err != nil {
		return err
	}
	if err := writeRegistrationRow(sheet, 2, [3]string{"ФИО", "Учебная группа", "Telegram-ник"}); err != nil {
		return err
	}
	for i, attendee := range attendees {
		username := attendee.TelegramUsername
		if username != "" {
			username = "@" + username
		}
		if err := writeRegistrationRow(sheet, i+3, [3]string{attendee.FullName, attendee.StudyGroup, username}); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(sheet, `</sheetData><mergeCells count="1"><mergeCell ref="A1:C1"/></mergeCells></worksheet>`); err != nil {
		return err
	}
	return book.Close()
}

func writeRegistrationRow(sheet io.Writer, row int, values [3]string) error {
	if _, err := fmt.Fprintf(sheet, `<row r="%d">`, row); err != nil {
		return err
	}
	// Inline strings preserve leading zeroes and keep user input from becoming formulas.
	for i, value := range values {
		if _, err := fmt.Fprintf(sheet, `<c r="%c%d" t="inlineStr"><is><t xml:space="preserve">`, 'A'+i, row); err != nil {
			return err
		}
		if err := xml.EscapeText(sheet, []byte(value)); err != nil {
			return err
		}
		if _, err := io.WriteString(sheet, "</t></is></c>"); err != nil {
			return err
		}
	}
	_, err := io.WriteString(sheet, "</row>")
	return err
}
