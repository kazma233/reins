// toml_document.go：providers / workspace 共用的 TOML 读写底座。
// 写入走 pelletier/go-toml/v2 的 unstable/edit 文档级手术编辑：只重写实际
// 改动的字节，其余注释、空行、键序与拼写原样保留。这里在 edit 之上只提供
// 「按路径同步整张表」的通用策略：
//   - 已有表逐键同步：已有键只替换值（保留键前/行尾注释），缺失键追加，
//     不再写入的旧键删除；表头及其注释不动
//   - 旧式数组表按元素同步（保留元素表头与元素内键注释），元素增删按索引
//   - 值类型不兼容（表/数组变标量等）才删除该路径重建
//   - 新建表/新键由 edit.Set 落在最近父表子树之后；空表也写独立表头
//   - 值语义相等时不动字节，保证幂等且不重排用户原有拼写
package support

import (
	"bytes"
	"errors"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable/edit"
)

// TOMLDocument 是一份保留排版的可编辑 TOML 文档；Document 非并发安全，
// 每次操作在调用方本地新建。
type TOMLDocument struct {
	doc    *edit.Document
	hasBOM bool
}

const utf8BOM = "\xef\xbb\xbf"

// emptyTableMarkerKey：edit.Set 只能通过写一个键来创建表头；空表先写这个
// 临时键再把键删掉，留下独立 [path] 表头（不把它退化成父表内联空表）。
// 只在新表上短暂出现，不会与已有用户键并存。
const emptyTableMarkerKey = "__reins_empty_table__"

// ParseTOMLDocument 解析一份 TOML 文档；空内容得到空文档。解析失败按
// edit.Parse 的错误返回（含行列/语义错误），不携带整份文档内容。
// 头部 UTF-8 BOM 在解析前剥离、写回时保留（兼容 Windows 编辑器写出的配置）。
func ParseTOMLDocument(content []byte) (*TOMLDocument, error) {
	hasBOM := bytes.HasPrefix(content, []byte(utf8BOM))
	if hasBOM {
		content = content[len(utf8BOM):]
	}
	doc, err := edit.Parse(content)
	if err != nil {
		return nil, err
	}
	return &TOMLDocument{doc: doc, hasBOM: hasBOM}, nil
}

// ReadTOMLSource 读取待解析的 TOML 配置源文件：文件不存在或空白内容返回
// nil（调用方按空文档处理）；其他读取错误原样返回，语法解析错误由调用方
// 按各自错误契约包装。
func ReadTOMLSource(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	if strings.TrimSpace(string(content)) == "" {
		return nil, nil
	}
	return content, nil
}

// String 返回当前文档文本（未改动部分逐字节保留；原 BOM 保留）。
func (d *TOMLDocument) String() string {
	if d.hasBOM {
		return utf8BOM + d.doc.String()
	}
	return d.doc.String()
}

// DecodeMap 将当前文档解码为 map[string]any（根恒为表）。
func (d *TOMLDocument) DecodeMap() (map[string]any, error) {
	var root map[string]any
	if err := d.doc.Unmarshal(&root); err != nil {
		return nil, err
	}
	if root == nil {
		root = map[string]any{}
	}
	return root, nil
}

// DecodeTOMLMap 解码 TOML 内容为根表；空白内容返回空表。
func DecodeTOMLMap(content []byte) (map[string]any, error) {
	content = bytes.TrimPrefix(content, []byte(utf8BOM))
	if strings.TrimSpace(string(content)) == "" {
		return map[string]any{}, nil
	}
	var root map[string]any
	if err := toml.Unmarshal(content, &root); err != nil {
		return nil, err
	}
	if root == nil {
		root = map[string]any{}
	}
	return root, nil
}

// EncodeTOML 用 go-toml/v2 编码一份完整 TOML 文本（预览示例等从零构造
// 的场景；落盘编辑不走整份编码）。
func EncodeTOML(value any) (string, error) {
	encoded, err := toml.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// Get 按 key 路径读取当前值；路径不存在返回 (nil, false)。
func (d *TOMLDocument) Get(path []string) (any, bool) {
	return d.doc.Get(path)
}

// Delete 删除路径指向的值/表/数组表元素，连同附着在它上面的注释；不存在
// 时为空操作。
func (d *TOMLDocument) Delete(path []string) {
	d.doc.Delete(path)
}

// SetValue 把路径指向的值设为 desired（标量、数组或表）。已有同值不动；
// 表值转交 SetTable 按键级同步；数组表按元素同步；旧值类型不兼容才删除
// 后重建。
func (d *TOMLDocument) SetValue(path []string, desired any) error {
	normalized := normalizeTOMLValue(desired)
	return d.withRollback(func() error {
		if table, ok := normalized.(map[string]any); ok {
			return d.setTable(path, table)
		}
		existing, exists := d.doc.Get(path)
		if !exists {
			return d.writeValue(path, normalized)
		}
		return d.reconcileValue(path, existing, normalized)
	})
}

// SetTable 让路径指向的表恰好由 desired 的键组成：已有表逐键同步并保留
// 注释，缺失键/表创建，旧键删除；旧值不是表时删除后重建。
func (d *TOMLDocument) SetTable(path []string, desired map[string]any) error {
	normalized := normalizeTOMLMap(desired)
	return d.withRollback(func() error {
		return d.setTable(path, normalized)
	})
}

// withRollback：表/数组同步是多次 edit 编辑的组合，任一步失败都恢复整个
// 文档，避免调用方拿到错误却留下半改写的配置。
func (d *TOMLDocument) withRollback(mutate func() error) error {
	original := d.doc.Bytes()
	if err := mutate(); err != nil {
		if restored, parseErr := edit.Parse(original); parseErr == nil {
			d.doc = restored
		}
		return err
	}
	return nil
}

func (d *TOMLDocument) setTable(path []string, normalized map[string]any) error {
	existing, exists := d.doc.Get(path)
	if exists {
		if existingMap, isMap := existing.(map[string]any); isMap {
			return d.syncTable(path, existingMap, normalized)
		}
		d.doc.Delete(path)
	}
	return d.writeTable(path, normalized)
}

// syncTable 按 desired 同步已有表：先原位更新/追加 desired 键，再删除
// 旧表中不再写入的键。existing 是文档当前解码树快照，不随编辑更新。
func (d *TOMLDocument) syncTable(path []string, existing map[string]any, desired map[string]any) error {
	for _, key := range sortedTOMLKeys(desired) {
		childPath := AppendTOMLPath(path, key)
		existingValue, exists := existing[key]
		if !exists {
			if err := d.writeValue(childPath, desired[key]); err != nil {
				return err
			}
			continue
		}
		if err := d.reconcileValue(childPath, existingValue, desired[key]); err != nil {
			return err
		}
	}
	var stale []string
	for key := range existing {
		if _, keep := desired[key]; !keep {
			stale = append(stale, key)
		}
	}
	sort.Strings(stale)
	for _, key := range stale {
		d.doc.Delete(AppendTOMLPath(path, key))
	}
	return nil
}

func (d *TOMLDocument) reconcileValue(path []string, existing any, desired any) error {
	if reflect.DeepEqual(existing, desired) {
		return nil
	}
	if desiredMap, ok := desired.(map[string]any); ok {
		if existingMap, ok := existing.(map[string]any); ok {
			return d.syncTable(path, existingMap, desiredMap)
		}
		d.doc.Delete(path)
		return d.writeTable(path, desiredMap)
	}
	if _, isMap := existing.(map[string]any); isMap {
		d.doc.Delete(path)
		return d.writeValue(path, desired)
	}
	if err := d.doc.Set(path, desired); err == nil {
		return nil
	}
	if existingArray, ok := existing.([]any); ok {
		if desiredArray, ok := desired.([]any); ok {
			return d.syncArrayOfTables(path, existingArray, desiredArray)
		}
	}
	// 类型不兼容（或数组元素类型变化）：删除后按新值重建。
	d.doc.Delete(path)
	return d.writeValue(path, desired)
}

// syncArrayOfTables：旧式 [[key]] 数组表无法整值 Set，按元素索引同步：
// 先裁掉多余元素，再逐元素同步键（保留元素表头与元素内键注释），最后
// 追加新增元素。任一侧出现非表元素时退回整路径重建。
func (d *TOMLDocument) syncArrayOfTables(path []string, existing []any, desired []any) error {
	for _, value := range existing {
		if _, ok := value.(map[string]any); !ok {
			return d.replaceArray(path, desired)
		}
	}
	for _, value := range desired {
		if _, ok := value.(map[string]any); !ok {
			return d.replaceArray(path, desired)
		}
	}
	for index := len(existing) - 1; index >= len(desired); index-- {
		d.doc.Delete(AppendTOMLPath(path, strconv.Itoa(index)))
	}
	common := len(existing)
	if len(desired) < common {
		common = len(desired)
	}
	for index := 0; index < common; index++ {
		existingTable := existing[index].(map[string]any)
		desiredTable := desired[index].(map[string]any)
		if err := d.syncTable(AppendTOMLPath(path, strconv.Itoa(index)), existingTable, desiredTable); err != nil {
			return err
		}
	}
	for index := len(existing); index < len(desired); index++ {
		if err := d.appendArrayTableElement(AppendTOMLPath(path, strconv.Itoa(index)), desired[index].(map[string]any)); err != nil {
			return err
		}
	}
	return nil
}

func (d *TOMLDocument) replaceArray(path []string, desired []any) error {
	d.doc.Delete(path)
	return d.writeValue(path, desired)
}

func (d *TOMLDocument) appendArrayTableElement(path []string, table map[string]any) error {
	if len(table) == 0 {
		markerPath := AppendTOMLPath(path, emptyTableMarkerKey)
		if err := d.doc.Set(markerPath, true); err != nil {
			return err
		}
		d.doc.Delete(markerPath)
		return nil
	}
	keys := sortedTOMLKeys(table)
	first := keys[0]
	for _, key := range keys {
		if _, isMap := table[key].(map[string]any); !isMap {
			first = key
			break
		}
	}
	if err := d.writeValue(AppendTOMLPath(path, first), table[first]); err != nil {
		return err
	}
	for _, key := range keys {
		if key == first {
			continue
		}
		if err := d.writeValue(AppendTOMLPath(path, key), table[key]); err != nil {
			return err
		}
	}
	return nil
}

func (d *TOMLDocument) writeValue(path []string, value any) error {
	if table, ok := value.(map[string]any); ok {
		return d.writeTable(path, table)
	}
	return d.doc.Set(path, value)
}

// writeTable 创建缺失表：先写标量/数组键，让首个 Set 落出 [header]，
// 再递归写子表，避免子表先出现导致父表头晚于子表。
func (d *TOMLDocument) writeTable(path []string, table map[string]any) error {
	if len(table) == 0 {
		markerPath := AppendTOMLPath(path, emptyTableMarkerKey)
		if err := d.doc.Set(markerPath, true); err != nil {
			return err
		}
		d.doc.Delete(markerPath)
		return nil
	}
	keys := sortedTOMLKeys(table)
	for _, key := range keys {
		if _, isMap := table[key].(map[string]any); isMap {
			continue
		}
		if err := d.doc.Set(AppendTOMLPath(path, key), table[key]); err != nil {
			return err
		}
	}
	for _, key := range keys {
		childTable, isMap := table[key].(map[string]any)
		if !isMap {
			continue
		}
		if err := d.writeTable(AppendTOMLPath(path, key), childTable); err != nil {
			return err
		}
	}
	return nil
}

// normalizeTOMLMap 把常见 Go 容器形态（map[string]string 等）规范为
// map[string]any，与 go-toml/v2 解码树同形，便于语义比较。
func normalizeTOMLMap(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = normalizeTOMLValue(value)
	}
	return out
}

func normalizeTOMLValue(value any) any {
	if value == nil {
		return nil
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return value
		}
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			out[iter.Key().String()] = normalizeTOMLValue(iter.Value().Interface())
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = normalizeTOMLValue(rv.Index(i).Interface())
		}
		return out
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		unsigned := rv.Uint()
		if unsigned <= math.MaxInt64 {
			return int64(unsigned)
		}
		return unsigned
	case reflect.Float32:
		return rv.Float()
	default:
		return value
	}
}

func sortedTOMLKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// AppendTOMLPath 返回追加一个 key 段的新路径切片，避免调用方共享底层数组。
func AppendTOMLPath(path []string, key string) []string {
	child := make([]string, len(path)+1)
	copy(child, path)
	child[len(path)] = key
	return child
}
