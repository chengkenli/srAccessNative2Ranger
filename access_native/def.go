/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package access_native
 *@file    def
 *@date    2025/4/24 10:34
 */

package access_native

import (
	"encoding/json"
	"strings"
)

type accessDetails struct {
	App     string
	Details []string
	User    string
	Revoke  bool
}

// 通过数据组合成新的json结构体，用于发起授予权限请求
func accessCbo(a *accessDetails) []string {
	// 用于存储分组后的数据
	groupedData := make(map[string]map[string]string)

	// 对数据进行分组
	for _, line := range a.Details {
		line = strings.NewReplacer("[", "", "]", "").Replace(line)
		// 保证一些权限指标能去除前后的空格
		line = strings.TrimSpace(line)
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			continue
		}

		catalog := parts[0]
		table := parts[1]
		permission := parts[2]

		if _, exists := groupedData[catalog]; !exists {
			groupedData[catalog] = make(map[string]string)
		}
		if _, exists := groupedData[catalog][permission]; !exists {
			groupedData[catalog][permission] = ""
		}
		groupedData[catalog][permission] += table + ","
	}
	// 构建JSON
	var result []string
	for catalog, permissions := range groupedData {
		for permission, tables := range permissions {
			tables = strings.TrimSuffix(tables, ",") // 移除最后的逗号

			var tablelistSuffix, tablelistTrim []string
			for _, item := range strings.Split(tables, ",") {
				if strings.HasSuffix(item, ".*") {
					//这代表是库级别的
					tablelistSuffix = append(tablelistSuffix, item)
				} else {
					//这代表是表级别的
					tablelistTrim = append(tablelistTrim, item)
				}
			}

			if tablelistSuffix != nil {
				jsonObj := map[string]interface{}{
					"starrocks":  a.App,
					"catalog":    catalog,
					"user":       a.User,
					"table":      strings.Join(tablelistSuffix, ","),
					"permission": permission,
					"revoke":     a.Revoke,
				}
				jsonStr, _ := json.Marshal(jsonObj)
				result = append(result, string(jsonStr))
			}

			if tablelistTrim != nil {
				for _, m := range splitSlice(tablelistTrim) {
					for _, item := range m {
						jsonObj := map[string]interface{}{
							"starrocks":  a.App,
							"catalog":    catalog,
							"user":       a.User,
							"table":      strings.Join(item, ","),
							"permission": permission,
							"revoke":     a.Revoke,
						}
						jsonStr, _ := json.Marshal(jsonObj)
						result = append(result, string(jsonStr))
					}
				}
			}
		}
	}
	return result
}

// 将数组中的不同库表名进行拆分
// [a.1,a.2,a.3,b.1,b.2,c.1]
// 按照库名进行拆分成不同的数组，就会拆分成
// [a.1,a.2,a.3]
// [b.1,b.2]
// [c.1]
func splitSlice(input []string) []map[string][]string {
	// 按库名进行分组
	grouped := make(map[string][]string)
	// 遍历数组，按库名分组
	for _, item := range input {
		parts := strings.Split(item, ".")
		if len(parts) != 2 {
			continue // 如果不符合预期的格式，则跳过
		}
		libName := parts[0]
		grouped[libName] = append(grouped[libName], item)
	}
	var m []map[string][]string
	// 输出结果
	for libName, items := range grouped {
		m = append(m, map[string][]string{
			libName: items,
		})
	}
	return m
}
