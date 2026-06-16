/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package access_ranger
 *@file    GetAccess
 *@date    2025/4/24 16:09
 */

package access_ranger

import (
	"encoding/json"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
	"strings"
)

func GetAccess(app, jsonapp, user string) []string {
	policys, err := GetPolicyByUser(app, user)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil
	}
	var result []string
	for _, policy := range policys {

		policy := strings.Split(policy, ">")[1]
		var a policyStructSingle
		err := json.Unmarshal([]byte(policy), &a)
		if err != nil {
			util.Loggrs.Error("ranger:", err.Error())
			util.Loggrs.Error(policy)
			continue
		}
		catalog := strings.Join(a.Resources.Catalog.Values, ",")
		user := strings.Join(a.PolicyItems[0].Users, ",")
		var table []string

		if a.Resources.Table.Values == nil && a.Resources.MaterializedView.Values == nil && a.Resources.View.Values == nil {
			for _, value := range a.Resources.Database.Values {
				if strings.Contains(value, util.Read.Default.Ranger.Mark) {
					continue
				}
				table = append(table, value+".*")
			}
		} else {

			var dbname string
			for _, value := range a.Resources.Database.Values {
				if strings.Contains(value, util.Read.Default.Ranger.Mark) {
					continue
				}
				dbname = value
			}
			for _, value := range a.Resources.Table.Values {
				if strings.Contains(value, util.Read.Default.Ranger.Mark) {
					continue
				}
				table = append(table, dbname+"."+value)
			}
			for _, value := range a.Resources.MaterializedView.Values {
				if strings.Contains(value, util.Read.Default.Ranger.Mark) {
					continue
				}
				table = append(table, dbname+"."+value)
			}
			for _, value := range a.Resources.View.Values {
				if strings.Contains(value, util.Read.Default.Ranger.Mark) {
					continue
				}
				table = append(table, dbname+"."+value)
			}
		}

		var permission []string
		for _, item := range a.PolicyItems {
			for _, access := range item.Accesses {
				permission = append(permission, access.Type)
			}
		}
		jsonObj := map[string]interface{}{
			"starrocks":  jsonapp,
			"catalog":    catalog,
			"user":       user,
			"table":      strings.Join(tools.FilterSlice(table), ","),
			"permission": strings.Join(tools.FilterSlice(permission), ","),
			"revoke":     false,
		}
		jsonStr, _ := json.Marshal(jsonObj)
		result = append(result, string(jsonStr))
	}
	return tools.FilterSlice(result)
}
