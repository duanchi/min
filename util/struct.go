package util

import "reflect"

// Nilable 安全解引用指针: nil 返回零值
func Nilable[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// IsZero 判断输入值是否为零值
// 规则：
// 基础类型：0、""、false
// slice/map/chan：nil 或者长度为0
// 指针：nil
// struct：所有字段都是零值
// interface：内部值为nil或者内部值是零值
func IsZero(v any) bool {
	if v == nil {
		return true
	}
	val := reflect.ValueOf(v)
	return isZeroValue(val)
}

func isZeroValue(val reflect.Value) bool {
	// 解引用指针、interface
	for val.Kind() == reflect.Ptr || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return true
		}
		val = val.Elem()
	}

	switch val.Kind() {
	case reflect.Bool:
		return !val.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return val.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return val.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return val.Float() == 0
	case reflect.String:
		return val.String() == ""
	case reflect.Slice, reflect.Map, reflect.Chan:
		return val.IsNil() || val.Len() == 0
	case reflect.Struct:
		for i := 0; i < val.NumField(); i++ {
			if !isZeroValue(val.Field(i)) {
				return false
			}
		}
		return true
	default:
		// 其他：func、unsafe pointer 等，nil才算zero
		return val.IsNil()
	}
}
