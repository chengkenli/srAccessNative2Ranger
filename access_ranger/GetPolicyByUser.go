/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package access_ranger
 *@file    GetPolicyByUser
 *@date    2025/4/24 14:09
 */

package access_ranger

import (
	"encoding/json"
	"fmt"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
	"strconv"
	"strings"
)

// GetPolicyByUser
// 获取指定服务下的策略信息列表
func GetPolicyByUser(app, user string) ([]string, error) {
	r, err := restys.R().Get(fmt.Sprintf(util.Read.Default.Ranger.URL+"/service/public/v2/api/service/%s/policy", app))
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}
	var b policyStructsAll
	err = json.Unmarshal(r.Body(), &b)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return nil, err
	}

	var policys []string
	var i int
	for _, c := range b {
		//从PolicyItems - users中获取目前账号是否存在列表中
	loop:
		for _, item := range c.PolicyItems {
			//账号
			for _, user := range strings.Split(user, ",") {
				if tools.StrInSlice(user, item.Users) {
					break
				} else {
					continue loop
				}
			}
			marshal, err := json.Marshal(&c)
			if err != nil {
				util.Loggrs.Error(err.Error())
				continue
			}
			//剔除无效的信息
			policy := strings.NewReplacer("},}}", "}}}").Replace(ReplaceResource(c, string(marshal)))
			policyid, _ := strconv.Atoi(util.P.PolicyId)

			if policyid == c.ID {
				util.Loggrs.Info("GET POLICY ->:", i, " ", policy)
				// 解析 JSON 字符串到一个 interface{} 类型的变量中
				var jsonData interface{}
				json.Unmarshal([]byte(policy), &jsonData)
				// 使用 json.MarshalIndent 格式化 JSON 数据
				formattedJSON, _ := json.MarshalIndent(jsonData, "", "    ")
				util.Loggrs.Info("GET FORMAT ->:", i, " \n", string(formattedJSON))
			} else {
				if policyid <= 0 {
					util.Loggrs.Info("GET POLICY ->:", i, " ", policy)
				}
			}
			policys = append(policys, fmt.Sprintf("%d>%s", c.ID, policy))
			i++
		}
	}
	return policys, nil
}
