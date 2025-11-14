/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package access_native
 *@file    GetAccess
 *@date    2025/4/24 11:00
 */

package access_native

import (
	"fmt"
	"github.com/fatih/color"
	"gorm.io/gorm"
	"sort"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
	"strings"
)

// GetAccess
// 返回json结构体权限结果集
func GetAccess(source *gorm.DB, jsonapp, user string) []string {
	var m []map[string]interface{}
	r := source.Raw("show grants for " + strings.ToLower(user)).Scan(&m)
	if r.Error != nil {
		util.Loggrs.Error(r.Error.Error())
	}
	var auth map[string]interface{}
	r = source.Raw("SHOW AUTHENTICATION FOR " + strings.ToLower(user)).Scan(&auth)
	if r.Error != nil {
		util.Loggrs.Error("native:", r.Error.Error())
	}
	var database, table, materialized, view, role []string
	for _, m2 := range m {
		c := color.New()
		var catalog string
		if m2["Catalog"] == nil {
			catalog = c.Add(color.FgHiBlue).Sprint("[default_catalog]")
		} else {
			catalog = m2["Catalog"].(string)
		}
		td := strings.Split(m2["Grants"].(string), " TO ")[0]
		if strings.Contains(td, "'") {
			role = append(role, strings.NewReplacer("'", "", "GRANT ", "").Replace(td))
			continue
		}
		data := strings.Split(strings.Split(m2["Grants"].(string), " TO ")[0], " ON ")
		grant := strings.NewReplacer("GRANT ", "", ", ", ",").Replace(data[0])
		//排序一下切片元素
		splitGrant := strings.Split(grant, ",")
		sort.Strings(splitGrant)
		grant = strings.Join(splitGrant, ",")

		/*库表归类*/
		if strings.Contains(data[1], "DATABASE") && !strings.Contains(data[1], "MATERIALIZED") && !strings.Contains(data[1], "VIEWS") {
			d := strings.Split(data[1], " ")
			database = append(database, fmt.Sprintf("%s|%s.*|%s", catalog, d[len(d)-1], grant))
			continue
		}
		if strings.Contains(data[1], "TABLE") {
			d := strings.Split(data[1], " ")
			table = append(table, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
			continue
		}
		if strings.Contains(data[1], "MATERIALIZED") {
			d := strings.Split(data[1], " ")
			if len(strings.Split(d[len(d)-1], ".")) == 2 {
				materialized = append(materialized, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
			}
			continue
		}
		if strings.Contains(data[1], "VIEW") || strings.Contains(data[1], "VIEWS") {
			d := strings.Split(data[1], " ")
			if len(strings.Split(d[len(d)-1], ".")) == 2 {
				view = append(view, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
			}
			continue
		}
	}

	var accessList []string
	/*指标归类展示*/
	sort.Strings(database)
	accessList = append(accessList, database...)

	sort.Strings(materialized)
	accessList = append(accessList, materialized...)

	sort.Strings(view)
	accessList = append(accessList, view...)

	sort.Strings(table)
	accessList = append(accessList, table...)

	if util.Read.Default.SkipLabel != nil {
		accessList = tools.RmEleCol(accessList)
	}
	//sort.Strings(row_access)
	//sort.Strings(masking)

	return accessCbo(
		&accessDetails{
			App:     jsonapp,
			Details: tools.FilterSlice(accessList),
			User:    user,
			Revoke:  false,
		})
}
