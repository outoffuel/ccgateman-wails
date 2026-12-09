package bus

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// PDFPoint ページユーザー空間上の座標
type PDFPoint struct {
	X float64
	Y float64
}

// PDFTextSpan PDFから抽出されたテキスト要素（座標・色付き）
type PDFTextSpan struct {
	Page  int
	X     float64
	Y     float64
	Font  string
	Text  string
	FillR float64
	FillG float64
	FillB float64
}

// PDFRect PDFから抽出された塗りつぶし矩形
type PDFRect struct {
	Page  int
	X     float64
	Y     float64
	W     float64
	H     float64
	FillR float64
	FillG float64
	FillB float64
}

// PDFPath PDFから抽出された描画パス（運休斜線「＼」等の判定用）
type PDFPath struct {
	Page      int
	MinX      float64
	MinY      float64
	MaxX      float64
	MaxY      float64
	Points    []PDFPoint
	PaintedOp string
}

// PDFPageContent 1ページ分の抽出要素
type PDFPageContent struct {
	PageNumber int
	Spans      []PDFTextSpan
	Rects      []PDFRect
	Paths      []PDFPath
}

type pdfRawObj struct {
	id         int
	dictBytes  []byte
	streamData []byte // 解凍済みストリーム（ストリームオブジェクトの場合）
	hasStream  bool
}

type pdfFontInfo struct {
	name      string
	toUnicode map[uint32]string
	twoByte   bool
}

var (
	rePDFObjStart  = regexp.MustCompile(`(?m)(?:^|[\r\n\s])(\d+)\s+\d+\s+obj\b`)
	rePDFRef       = regexp.MustCompile(`(\d+)\s+\d+\s+R\b`)
	rePDFKeyRef    = regexp.MustCompile(`/([A-Za-z0-9_.\-+]+)\s+(\d+)\s+\d+\s+R\b`)
	reCMapBfChar   = regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`)
	reCMapBfRange  = regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`)
	reCMapCodeSp   = regexp.MustCompile(`(?s)begincodespacerange(.*?)endcodespacerange`)
	reHexPair      = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
	reHexRangeArr  = regexp.MustCompile(`(?s)<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*\[(.*?)\]`)
	reHexRangeScal = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
	reHexSingle    = regexp.MustCompile(`<([0-9A-Fa-f]+)>`)
)

// ExtractPDFPages 純粋GoでPDFの各ページからテキスト・塗りつぶし矩形・描画パスを抽出する
func ExtractPDFPages(pdfBytes []byte) ([]PDFPageContent, error) {
	if !bytes.Contains(pdfBytes[:minInt(len(pdfBytes), 1024)], []byte("%PDF")) {
		return nil, fmt.Errorf("invalid PDF header")
	}

	objs := parsePDFObjects(pdfBytes)
	if len(objs) == 0 {
		return nil, fmt.Errorf("no PDF objects found")
	}

	pageIDs := collectOrderedPageIDs(objs)
	if len(pageIDs) == 0 {
		return nil, fmt.Errorf("no PDF pages found")
	}

	var pages []PDFPageContent
	for idx, pid := range pageIDs {
		pageObj := objs[pid]
		if pageObj == nil {
			continue
		}
		fonts := resolvePageFonts(pageObj, objs)
		contentBytes := collectPageContentStream(pageObj, objs)
		if len(contentBytes) == 0 {
			continue
		}
		spans, rects, paths := interpretPDFContentStream(idx+1, contentBytes, fonts)
		pages = append(pages, PDFPageContent{
			PageNumber: idx + 1,
			Spans:      spans,
			Rects:      rects,
			Paths:      paths,
		})
	}

	if len(pages) == 0 {
		return nil, fmt.Errorf("failed to extract any page content from PDF")
	}
	return pages, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func parsePDFObjects(data []byte) map[int]*pdfRawObj {
	objs := make(map[int]*pdfRawObj)
	locs := rePDFObjStart.FindAllSubmatchIndex(data, -1)
	for _, loc := range locs {
		idStr := string(data[loc[2]:loc[3]])
		id, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}
		bodyStart := loc[1]
		endIdx := bytes.Index(data[bodyStart:], []byte("endobj"))
		if endIdx < 0 {
			continue
		}
		body := data[bodyStart : bodyStart+endIdx]
		raw := &pdfRawObj{id: id}

		streamPos := bytes.Index(body, []byte("stream"))
		if streamPos >= 0 {
			dictPart := body[:streamPos]
			raw.dictBytes = bytes.TrimSpace(dictPart)
			// stream の直後の改行 (\r\n または \n) をスキップ
			sStart := streamPos + len("stream")
			if sStart < len(body) && body[sStart] == '\r' {
				sStart++
			}
			if sStart < len(body) && body[sStart] == '\n' {
				sStart++
			}
			endStreamPos := bytes.LastIndex(body[sStart:], []byte("endstream"))
			if endStreamPos >= 0 {
				streamBytes := body[sStart : sStart+endStreamPos]
				streamBytes = bytes.TrimRight(streamBytes, "\r\n")
				raw.hasStream = true
				if bytes.Contains(dictPart, []byte("/FlateDecode")) {
					if dec, derr := decompressFlate(streamBytes); derr == nil {
						raw.streamData = dec
					} else {
						raw.streamData = streamBytes
					}
				} else {
					raw.streamData = streamBytes
				}
			}
		} else {
			raw.dictBytes = bytes.TrimSpace(body)
		}
		objs[id] = raw
	}

	// /Type /ObjStm 圧縮オブジェクトストリームを展開（必要に応じて）
	var objStmIDs []int
	for id, obj := range objs {
		if obj.hasStream && len(obj.streamData) > 0 && bytes.Contains(obj.dictBytes, []byte("/ObjStm")) {
			objStmIDs = append(objStmIDs, id)
		}
	}
	for _, id := range objStmIDs {
		unpackObjStm(objs[id], objs)
	}

	return objs
}

func decompressFlate(src []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 32*1024*1024))
}

func unpackObjStm(stm *pdfRawObj, objs map[int]*pdfRawObj) {
	n := extractDictInt(stm.dictBytes, "/N")
	first := extractDictInt(stm.dictBytes, "/First")
	if n <= 0 || first <= 0 || first > len(stm.streamData) {
		return
	}
	headerFields := strings.Fields(string(stm.streamData[:first]))
	if len(headerFields) < n*2 {
		return
	}
	type pair struct {
		objID  int
		offset int
	}
	pairs := make([]pair, 0, n)
	for i := 0; i < n; i++ {
		oid, err1 := strconv.Atoi(headerFields[i*2])
		off, err2 := strconv.Atoi(headerFields[i*2+1])
		if err1 != nil || err2 != nil {
			continue
		}
		pairs = append(pairs, pair{objID: oid, offset: off})
	}
	body := stm.streamData[first:]
	for i, p := range pairs {
		if _, exists := objs[p.objID]; exists {
			continue
		}
		start := p.offset
		end := len(body)
		if i+1 < len(pairs) {
			end = pairs[i+1].offset
		}
		if start < 0 || start >= len(body) || end < start || end > len(body) {
			continue
		}
		objs[p.objID] = &pdfRawObj{
			id:        p.objID,
			dictBytes: bytes.TrimSpace(body[start:end]),
		}
	}
}

func extractDictInt(dict []byte, key string) int {
	re := regexp.MustCompile(regexp.QuoteMeta(key) + `\s+(\d+)`)
	m := re.FindSubmatch(dict)
	if len(m) < 2 {
		return -1
	}
	v, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return -1
	}
	return v
}

func isPageObject(dict []byte) bool {
	// /Type /Page かつ /Type /Pages でないこと
	re := regexp.MustCompile(`/Type\s*/Page\b`)
	return re.Match(dict)
}

func isPagesObject(dict []byte) bool {
	re := regexp.MustCompile(`/Type\s*/Pages\b`)
	return re.Match(dict)
}

func collectOrderedPageIDs(objs map[int]*pdfRawObj) []int {
	// ルートの /Pages オブジェクトを探索して /Kids 順に再帰収集
	var rootPagesID int
	for id, obj := range objs {
		if isPagesObject(obj.dictBytes) && !bytes.Contains(obj.dictBytes, []byte("/Parent")) {
			rootPagesID = id
			break
		}
	}
	var ordered []int
	visited := make(map[int]bool)
	var walk func(id int)
	walk = func(id int) {
		if visited[id] {
			return
		}
		visited[id] = true
		obj := objs[id]
		if obj == nil {
			return
		}
		if isPageObject(obj.dictBytes) {
			ordered = append(ordered, id)
			return
		}
		kidsRe := regexp.MustCompile(`(?s)/Kids\s*\[(.*?)\]`)
		if m := kidsRe.FindSubmatch(obj.dictBytes); len(m) >= 2 {
			for _, rm := range rePDFRef.FindAllSubmatch(m[1], -1) {
				kidID, err := strconv.Atoi(string(rm[1]))
				if err == nil {
					walk(kidID)
				}
			}
		}
	}
	if rootPagesID > 0 {
		walk(rootPagesID)
	}
	if len(ordered) > 0 {
		return ordered
	}

	// フォールバック: オブジェクトID昇順
	for id, obj := range objs {
		if isPageObject(obj.dictBytes) {
			ordered = append(ordered, id)
		}
	}
	sort.Ints(ordered)
	return ordered
}

func extractSubDict(dict []byte, key string) []byte {
	idx := bytes.Index(dict, []byte(key))
	if idx < 0 {
		return nil
	}
	rest := bytes.TrimSpace(dict[idx+len(key):])
	if !bytes.HasPrefix(rest, []byte("<<")) {
		return nil
	}
	depth := 0
	for i := 0; i < len(rest)-1; i++ {
		if rest[i] == '<' && rest[i+1] == '<' {
			depth++
			i++
		} else if rest[i] == '>' && rest[i+1] == '>' {
			depth--
			i++
			if depth == 0 {
				return rest[:i+1]
			}
		}
	}
	return nil
}

func resolvePageFonts(pageObj *pdfRawObj, objs map[int]*pdfRawObj) map[string]*pdfFontInfo {
	fonts := make(map[string]*pdfFontInfo)
	resDict := extractSubDict(pageObj.dictBytes, "/Resources")
	if resDict == nil {
		// /Resources N 0 R 形式の場合
		re := regexp.MustCompile(`/Resources\s+(\d+)\s+\d+\s+R\b`)
		if m := re.FindSubmatch(pageObj.dictBytes); len(m) >= 2 {
			if rid, err := strconv.Atoi(string(m[1])); err == nil && objs[rid] != nil {
				resDict = objs[rid].dictBytes
			}
		}
	}
	if resDict == nil {
		resDict = pageObj.dictBytes
	}

	fontDict := extractSubDict(resDict, "/Font")
	if fontDict == nil {
		re := regexp.MustCompile(`/Font\s+(\d+)\s+\d+\s+R\b`)
		if m := re.FindSubmatch(resDict); len(m) >= 2 {
			if fid, err := strconv.Atoi(string(m[1])); err == nil && objs[fid] != nil {
				fontDict = objs[fid].dictBytes
			}
		}
	}
	if fontDict == nil {
		return fonts
	}

	for _, m := range rePDFKeyRef.FindAllSubmatch(fontDict, -1) {
		fontName := string(m[1])
		fontObjID, err := strconv.Atoi(string(m[2]))
		if err != nil {
			continue
		}
		fObj := objs[fontObjID]
		if fObj == nil {
			continue
		}
		info := &pdfFontInfo{name: fontName}
		if bytes.Contains(fObj.dictBytes, []byte("/Identity-H")) || bytes.Contains(fObj.dictBytes, []byte("/Type0")) {
			info.twoByte = true
		}
		reTU := regexp.MustCompile(`/ToUnicode\s+(\d+)\s+\d+\s+R\b`)
		if tum := reTU.FindSubmatch(fObj.dictBytes); len(tum) >= 2 {
			if tuID, err2 := strconv.Atoi(string(tum[1])); err2 == nil && objs[tuID] != nil && len(objs[tuID].streamData) > 0 {
				cmap, twoByte := parseToUnicodeCMap(string(objs[tuID].streamData))
				info.toUnicode = cmap
				if twoByte {
					info.twoByte = true
				}
			}
		}
		fonts[fontName] = info
	}
	return fonts
}

func parseToUnicodeCMap(cmapText string) (map[uint32]string, bool) {
	mapping := make(map[uint32]string)
	twoByte := false

	for _, blk := range reCMapCodeSp.FindAllStringSubmatch(cmapText, -1) {
		for _, pair := range reHexPair.FindAllStringSubmatch(blk[1], -1) {
			if len(pair[1]) >= 4 {
				twoByte = true
			}
		}
	}

	for _, blk := range reCMapBfChar.FindAllStringSubmatch(cmapText, -1) {
		for _, pair := range reHexPair.FindAllStringSubmatch(blk[1], -1) {
			if len(pair[1]) >= 4 {
				twoByte = true
			}
			srcVal, err := strconv.ParseUint(pair[1], 16, 32)
			if err != nil {
				continue
			}
			if decoded := decodeUTF16BEHex(pair[2]); decoded != "" {
				mapping[uint32(srcVal)] = decoded
			}
		}
	}

	for _, blk := range reCMapBfRange.FindAllStringSubmatch(cmapText, -1) {
		content := blk[1]
		// 配列形式: <s1> <s2> [<d1> <d2> ...]
		for _, m := range reHexRangeArr.FindAllStringSubmatch(content, -1) {
			if len(m[1]) >= 4 {
				twoByte = true
			}
			s1, err1 := strconv.ParseUint(m[1], 16, 32)
			if err1 != nil {
				continue
			}
			dsts := reHexSingle.FindAllStringSubmatch(m[3], -1)
			for i, d := range dsts {
				if decoded := decodeUTF16BEHex(d[1]); decoded != "" {
					mapping[uint32(s1)+uint32(i)] = decoded
				}
			}
		}
		// 配列部分を除去した後にスカラー形式をパース
		cleaned := reHexRangeArr.ReplaceAllString(content, "")
		for _, m := range reHexRangeScal.FindAllStringSubmatch(cleaned, -1) {
			if len(m[1]) >= 4 {
				twoByte = true
			}
			s1, err1 := strconv.ParseUint(m[1], 16, 32)
			s2, err2 := strconv.ParseUint(m[2], 16, 32)
			d1, err3 := strconv.ParseUint(m[3], 16, 32)
			if err1 != nil || err2 != nil || err3 != nil || s2 < s1 || (s2-s1) > 4096 {
				continue
			}
			for i := uint64(0); i <= (s2 - s1); i++ {
				mapping[uint32(s1+i)] = string(rune(d1 + i))
			}
		}
	}

	return mapping, twoByte
}

func decodeUTF16BEHex(hexStr string) string {
	if len(hexStr)%2 != 0 {
		hexStr = "0" + hexStr
	}
	b, err := hex.DecodeString(hexStr)
	if err != nil || len(b) == 0 {
		return ""
	}
	if len(b) == 1 {
		return string(rune(b[0]))
	}
	u16 := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u16 = append(u16, uint16(b[i])<<8|uint16(b[i+1]))
	}
	return string(utf16.Decode(u16))
}

func collectPageContentStream(pageObj *pdfRawObj, objs map[int]*pdfRawObj) []byte {
	// /Contents [5 0 R 6 0 R] または /Contents 5 0 R
	reArr := regexp.MustCompile(`(?s)/Contents\s*\[(.*?)\]`)
	if m := reArr.FindSubmatch(pageObj.dictBytes); len(m) >= 2 {
		var buf bytes.Buffer
		for _, rm := range rePDFRef.FindAllSubmatch(m[1], -1) {
			if cid, err := strconv.Atoi(string(rm[1])); err == nil && objs[cid] != nil {
				buf.Write(objs[cid].streamData)
				buf.WriteByte('\n')
			}
		}
		return buf.Bytes()
	}
	reSingle := regexp.MustCompile(`/Contents\s+(\d+)\s+\d+\s+R\b`)
	if m := reSingle.FindSubmatch(pageObj.dictBytes); len(m) >= 2 {
		if cid, err := strconv.Atoi(string(m[1])); err == nil && objs[cid] != nil {
			return objs[cid].streamData
		}
	}
	return nil
}

// =========================================================================
// PDF コンテンツストリームレキサー＆インタプリタ
// =========================================================================

type pdfTokenKind int

const (
	tokWord pdfTokenKind = iota
	tokName
	tokLiteralStr
	tokHexStr
	tokArrayStart
	tokArrayEnd
)

type pdfToken struct {
	kind pdfTokenKind
	val  string
}

func tokenizePDFStream(src []byte) []pdfToken {
	var tokens []pdfToken
	n := len(src)
	i := 0
	for i < n {
		c := src[i]
		// 空白スキップ
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == 0 {
			i++
			continue
		}
		// コメントスキップ
		if c == '%' {
			for i < n && src[i] != '\r' && src[i] != '\n' {
				i++
			}
			continue
		}
		// 辞書 << >> はそのまま読み飛ばし（BDC プロパティ辞書など）
		if c == '<' && i+1 < n && src[i+1] == '<' {
			depth := 1
			i += 2
			for i < n-1 && depth > 0 {
				if src[i] == '<' && src[i+1] == '<' {
					depth++
					i += 2
				} else if src[i] == '>' && src[i+1] == '>' {
					depth--
					i += 2
				} else {
					i++
				}
			}
			continue
		}
		// 16進文字列 <...>
		if c == '<' {
			i++
			var sb strings.Builder
			for i < n && src[i] != '>' {
				ch := src[i]
				if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
					sb.WriteByte(ch)
				}
				i++
			}
			if i < n && src[i] == '>' {
				i++
			}
			tokens = append(tokens, pdfToken{kind: tokHexStr, val: sb.String()})
			continue
		}
		// リテラル文字列 (...)
		if c == '(' {
			i++
			depth := 1
			var buf []byte
			for i < n && depth > 0 {
				ch := src[i]
				if ch == '\\' && i+1 < n {
					i++
					esc := src[i]
					switch esc {
					case 'n':
						buf = append(buf, '\n')
					case 'r':
						buf = append(buf, '\r')
					case 't':
						buf = append(buf, '\t')
					case 'b':
						buf = append(buf, '\b')
					case 'f':
						buf = append(buf, '\f')
					case '(', ')', '\\':
						buf = append(buf, esc)
					case '\r':
						if i+1 < n && src[i+1] == '\n' {
							i++
						}
					case '\n':
						// 行継続
					default:
						if esc >= '0' && esc <= '7' {
							oct := []byte{esc}
							for k := 0; k < 2 && i+1 < n && src[i+1] >= '0' && src[i+1] <= '7'; k++ {
								i++
								oct = append(oct, src[i])
							}
							if v, err := strconv.ParseUint(string(oct), 8, 8); err == nil {
								buf = append(buf, byte(v))
							}
						} else {
							buf = append(buf, esc)
						}
					}
					i++
					continue
				}
				if ch == '(' {
					depth++
					buf = append(buf, ch)
				} else if ch == ')' {
					depth--
					if depth > 0 {
						buf = append(buf, ch)
					}
				} else {
					buf = append(buf, ch)
				}
				i++
			}
			tokens = append(tokens, pdfToken{kind: tokLiteralStr, val: string(buf)})
			continue
		}
		if c == '[' {
			tokens = append(tokens, pdfToken{kind: tokArrayStart, val: "["})
			i++
			continue
		}
		if c == ']' {
			tokens = append(tokens, pdfToken{kind: tokArrayEnd, val: "]"})
			i++
			continue
		}
		if c == '/' {
			i++
			start := i
			for i < n && !isPDFDelimiter(src[i]) {
				i++
			}
			tokens = append(tokens, pdfToken{kind: tokName, val: string(src[start:i])})
			continue
		}
		// 通常の数値またはオペレータ
		start := i
		for i < n && !isPDFDelimiter(src[i]) {
			i++
		}
		tokens = append(tokens, pdfToken{kind: tokWord, val: string(src[start:i])})
	}
	return tokens
}

func isPDFDelimiter(c byte) bool {
	switch c {
	case ' ', '\t', '\r', '\n', '\f', 0, '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

type pdfGraphicsState struct {
	ctm   [6]float64
	fillR float64
	fillG float64
	fillB float64
	font  string
}

func identityMatrix() [6]float64 {
	return [6]float64{1, 0, 0, 1, 0, 0}
}

func multiplyMatrix(m1, m2 [6]float64) [6]float64 {
	return [6]float64{
		m1[0]*m2[0] + m1[1]*m2[2],
		m1[0]*m2[1] + m1[1]*m2[3],
		m1[2]*m2[0] + m1[3]*m2[2],
		m1[2]*m2[1] + m1[3]*m2[3],
		m1[4]*m2[0] + m1[5]*m2[2] + m2[4],
		m1[4]*m2[1] + m1[5]*m2[3] + m2[5],
	}
}

func applyMatrix(m [6]float64, x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

type pendingRect struct {
	x, y, w, h float64
}

func interpretPDFContentStream(pageNum int, stream []byte, fonts map[string]*pdfFontInfo) ([]PDFTextSpan, []PDFRect, []PDFPath) {
	tokens := tokenizePDFStream(stream)
	var spans []PDFTextSpan
	var rects []PDFRect
	var paths []PDFPath

	state := pdfGraphicsState{
		ctm:   identityMatrix(),
		fillR: 0,
		fillG: 0,
		fillB: 0,
	}
	var stateStack []pdfGraphicsState

	tm := identityMatrix()
	tlm := identityMatrix()
	leading := 0.0

	var pendingRects []pendingRect
	var pendingPts []PDFPoint
	var operands []pdfToken
	inArray := false
	var arrayTokens []pdfToken

	popFloats := func(count int) ([]float64, bool) {
		if len(operands) < count {
			return nil, false
		}
		res := make([]float64, count)
		start := len(operands) - count
		for i := 0; i < count; i++ {
			v, err := strconv.ParseFloat(operands[start+i].val, 64)
			if err != nil {
				return nil, false
			}
			res[i] = v
		}
		return res, true
	}

	decodeToken := func(tok pdfToken, fontName string) string {
		f := fonts[fontName]
		if tok.kind == tokHexStr {
			if f != nil && len(f.toUnicode) > 0 {
				step := 2
				if f.twoByte {
					step = 4
				}
				var sb strings.Builder
				hx := tok.val
				if len(hx)%step != 0 {
					hx += strings.Repeat("0", step-(len(hx)%step))
				}
				for i := 0; i+step <= len(hx); i += step {
					code, err := strconv.ParseUint(hx[i:i+step], 16, 32)
					if err != nil {
						continue
					}
					if mapped, ok := f.toUnicode[uint32(code)]; ok {
						sb.WriteString(mapped)
					}
				}
				return sb.String()
			}
			if b, err := hex.DecodeString(tok.val); err == nil {
				return decodeWinAnsiBytes(b)
			}
			return ""
		}
		if tok.kind == tokLiteralStr {
			b := []byte(tok.val)
			if f != nil && len(f.toUnicode) > 0 {
				var sb strings.Builder
				if f.twoByte && len(b)%2 == 0 {
					for i := 0; i+1 < len(b); i += 2 {
						code := uint32(b[i])<<8 | uint32(b[i+1])
						if mapped, ok := f.toUnicode[code]; ok {
							sb.WriteString(mapped)
						}
					}
					return sb.String()
				}
				for _, ch := range b {
					if mapped, ok := f.toUnicode[uint32(ch)]; ok {
						sb.WriteString(mapped)
					} else {
						sb.WriteRune(winAnsiRune(ch))
					}
				}
				return sb.String()
			}
			return decodeWinAnsiBytes(b)
		}
		return ""
	}

	emitText := func(txt string) {
		trimmed := strings.TrimSpace(txt)
		if trimmed == "" {
			return
		}
		combined := multiplyMatrix(tm, state.ctm)
		x, y := applyMatrix(combined, 0, 0)
		spans = append(spans, PDFTextSpan{
			Page:  pageNum,
			X:     x,
			Y:     y,
			Font:  state.font,
			Text:  trimmed,
			FillR: state.fillR,
			FillG: state.fillG,
			FillB: state.fillB,
		})
	}

	flushPaintedPath := func(op string) {
		isFill := op == "f" || op == "F" || op == "f*" || op == "B" || op == "B*" || op == "b" || op == "b*"
		if isFill && len(pendingRects) > 0 {
			for _, pr := range pendingRects {
				x1, y1 := applyMatrix(state.ctm, pr.x, pr.y)
				x2, y2 := applyMatrix(state.ctm, pr.x+pr.w, pr.y+pr.h)
				minX, maxX := math.Min(x1, x2), math.Max(x1, x2)
				minY, maxY := math.Min(y1, y2), math.Max(y1, y2)
				rects = append(rects, PDFRect{
					Page:  pageNum,
					X:     minX,
					Y:     minY,
					W:     maxX - minX,
					H:     maxY - minY,
					FillR: state.fillR,
					FillG: state.fillG,
					FillB: state.fillB,
				})
			}
		}
		if len(pendingPts) >= 2 {
			minX, maxX := pendingPts[0].X, pendingPts[0].X
			minY, maxY := pendingPts[0].Y, pendingPts[0].Y
			for _, pt := range pendingPts[1:] {
				if pt.X < minX {
					minX = pt.X
				}
				if pt.X > maxX {
					maxX = pt.X
				}
				if pt.Y < minY {
					minY = pt.Y
				}
				if pt.Y > maxY {
					maxY = pt.Y
				}
			}
			ptsCopy := append([]PDFPoint(nil), pendingPts...)
			paths = append(paths, PDFPath{
				Page:      pageNum,
				MinX:      minX,
				MinY:      minY,
				MaxX:      maxX,
				MaxY:      maxY,
				Points:    ptsCopy,
				PaintedOp: op,
			})
		}
		pendingRects = nil
		pendingPts = nil
	}

	for _, tok := range tokens {
		if tok.kind == tokArrayStart {
			inArray = true
			arrayTokens = nil
			continue
		}
		if tok.kind == tokArrayEnd {
			inArray = false
			continue
		}
		if inArray {
			arrayTokens = append(arrayTokens, tok)
			continue
		}

		if tok.kind != tokWord {
			operands = append(operands, tok)
			continue
		}

		// 数値ならオペランドに積む
		if isNumberToken(tok.val) {
			operands = append(operands, tok)
			continue
		}

		// PDFオペレータ処理
		switch tok.val {
		case "q":
			stateStack = append(stateStack, state)
		case "Q":
			if len(stateStack) > 0 {
				state = stateStack[len(stateStack)-1]
				stateStack = stateStack[:len(stateStack)-1]
			}
		case "cm":
			if v, ok := popFloats(6); ok {
				m := [6]float64{v[0], v[1], v[2], v[3], v[4], v[5]}
				state.ctm = multiplyMatrix(m, state.ctm)
			}
		case "rg":
			if v, ok := popFloats(3); ok {
				state.fillR, state.fillG, state.fillB = v[0], v[1], v[2]
			}
		case "g":
			if v, ok := popFloats(1); ok {
				state.fillR, state.fillG, state.fillB = v[0], v[0], v[0]
			}
		case "re":
			if v, ok := popFloats(4); ok {
				pendingRects = append(pendingRects, pendingRect{x: v[0], y: v[1], w: v[2], h: v[3]})
			}
		case "m":
			if v, ok := popFloats(2); ok {
				x, y := applyMatrix(state.ctm, v[0], v[1])
				pendingPts = append(pendingPts, PDFPoint{X: x, Y: y})
			}
		case "l":
			if v, ok := popFloats(2); ok {
				x, y := applyMatrix(state.ctm, v[0], v[1])
				pendingPts = append(pendingPts, PDFPoint{X: x, Y: y})
			}
		case "f", "F", "f*", "B", "B*", "b", "b*", "S", "s":
			flushPaintedPath(tok.val)
		case "n":
			// クリッピング等（描画しないパス）を破棄
			pendingRects = nil
			pendingPts = nil
		case "BT":
			tm = identityMatrix()
			tlm = identityMatrix()
		case "ET":
			// テキストブロック終了（state.font は維持）
		case "Tf":
			if len(operands) >= 2 && operands[len(operands)-2].kind == tokName {
				state.font = operands[len(operands)-2].val
			}
		case "TL":
			if v, ok := popFloats(1); ok {
				leading = v[0]
			}
		case "Tm":
			if v, ok := popFloats(6); ok {
				tm = [6]float64{v[0], v[1], v[2], v[3], v[4], v[5]}
				tlm = tm
			}
		case "Td":
			if v, ok := popFloats(2); ok {
				tr := [6]float64{1, 0, 0, 1, v[0], v[1]}
				tlm = multiplyMatrix(tr, tlm)
				tm = tlm
			}
		case "TD":
			if v, ok := popFloats(2); ok {
				leading = -v[1]
				tr := [6]float64{1, 0, 0, 1, v[0], v[1]}
				tlm = multiplyMatrix(tr, tlm)
				tm = tlm
			}
		case "T*":
			tr := [6]float64{1, 0, 0, 1, 0, -leading}
			tlm = multiplyMatrix(tr, tlm)
			tm = tlm
		case "Tj":
			if len(operands) >= 1 {
				emitText(decodeToken(operands[len(operands)-1], state.font))
			}
		case "TJ":
			var sb strings.Builder
			for _, at := range arrayTokens {
				if at.kind == tokHexStr || at.kind == tokLiteralStr {
					sb.WriteString(decodeToken(at, state.font))
				}
			}
			emitText(sb.String())
			arrayTokens = nil
		case "'":
			tr := [6]float64{1, 0, 0, 1, 0, -leading}
			tlm = multiplyMatrix(tr, tlm)
			tm = tlm
			if len(operands) >= 1 {
				emitText(decodeToken(operands[len(operands)-1], state.font))
			}
		case "\"":
			tr := [6]float64{1, 0, 0, 1, 0, -leading}
			tlm = multiplyMatrix(tr, tlm)
			tm = tlm
			if len(operands) >= 1 {
				emitText(decodeToken(operands[len(operands)-1], state.font))
			}
		}
		operands = operands[:0]
	}

	return spans, rects, paths
}

func isNumberToken(s string) bool {
	if s == "" {
		return false
	}
	hasDigit := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			hasDigit = true
			continue
		}
		if (c == '+' || c == '-') && i == 0 {
			continue
		}
		if c == '.' {
			continue
		}
		return false
	}
	return hasDigit
}

func decodeWinAnsiBytes(b []byte) string {
	var sb strings.Builder
	for _, ch := range b {
		sb.WriteRune(winAnsiRune(ch))
	}
	return sb.String()
}

func winAnsiRune(ch byte) rune {
	if ch < 0x80 {
		return rune(ch)
	}
	return rune(ch)
}
