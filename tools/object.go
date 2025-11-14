/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package tools
 *@file    object
 *@date    2025/4/23 16:32
 */

package tools

import (
	"fmt"
	"gorm.io/gorm"
	"srAccessNative2Ranger/util"
	"strconv"
	"strings"
	"unicode"
)

type SrAvgs struct {
	Host string
	Port int
	User string
	Pass string
}

// FilterSlice /*数组去重*/
func FilterSlice(strs []string) []string {
	result := []string{}
	tempMap := map[string]byte{} // 存放不重复字符串
	for _, e := range strs {
		l := len(tempMap)
		tempMap[e] = 0
		if len(tempMap) != l { // 加入map后，map长度变化，则元素不重复
			result = append(result, e)
		}
	}
	return result
}

// ContainsAlnum
// 判断 []string 中是否包含字母数字字符，不区分大小写
func ContainsAlnum(slice []string) bool {
	for _, str := range slice {
		for _, r := range str {
			// Check if the character is a letter or a number
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				return true // Found a letter or number, return true
			}
		}
	}
	return false // No letters or numbers found in any string
}

// AccessControl
// 检查当前集群，属于native鉴权，还是ranger鉴权
func AccessControl(db *gorm.DB) string {
	var ac map[string]interface{}
	r := db.Raw("admin show frontend config like 'access_control'").Scan(&ac)
	if r.Error != nil {
		fmt.Println(r.Error.Error())
		return "native"
	}
	if ac == nil {
		return "native"
	}
	return ac["Value"].(string)
}

func GetNickName(app string) string {
	var nickname string
	for _, m := range util.MetaLink {
		if m["app"].(string) == app {
			nickname = m["nickname"].(string)
			break
		}
	}
	return nickname
}

func Version(db *gorm.DB) float64 {
	sql := fmt.Sprintf("select current_version() as version")
	var m map[string]interface{}
	db.Raw(sql).Scan(&m)
	version, _ := strconv.ParseFloat(fmt.Sprintf("%s.%s", strings.Split(strings.Split(m["version"].(string), " ")[0], ".")[0], strings.Split(strings.Split(m["version"].(string), " ")[0], ".")[1]), 64)
	return version
}

// StrInSlice 检查数组中是否存在某个元素
func StrInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}

// FindtoUser
// 判断native账号是否已经存在，如存在则忽略，如不存在，那么就新建
func FindtoUser(db *gorm.DB, user string) {
	user = strings.ToLower(user)

	var m []map[string]interface{}
	r := db.Raw("show grants for " + user).Scan(&m)
	if r.Error != nil {
		util.Loggrs.Error(r.Error.Error())
	}
	if m == nil {
		db.Exec("create user " + user)
	}
}

// RmEleSlice
// 从切片中删除某个元素
// @parm slice
// @parm element
// @result slice
func RmEleSlice(slice []string, target string) []string {
	result := make([]string, 0, len(slice))
	for _, item := range slice {
		if item != target {
			result = append(result, item)
		}
	}
	return result
}

// RmEleCol
// 需要忽略的权限指标
// @parm accesslist
// @parm slice
func RmEleCol(access []string) []string {
	var lastaccess []string
	for _, line := range access {
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			continue
		}
		// 处理权限部分（第三个字段）
		permissions := strings.Split(parts[2], ",")
		newPermissions := make([]string, 0)
		for _, perm := range permissions {
			for _, label := range util.Read.Default.SkipLabel {
				if strings.TrimSpace(strings.ToLower(perm)) != strings.ToLower(label) {
					newPermissions = append(newPermissions, perm)
				}
			}
		}
		parts[2] = strings.Join(newPermissions, ",")
		lastaccess = append(lastaccess, strings.Join(parts, "|"))
	}
	return lastaccess
}
