/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package access_ranger
 *@file    DeletePolicyByUser
 *@date    2025/4/24 14:14
 */

package access_ranger

import (
	"fmt"
	"srAccessNative2Ranger/util"
	"strconv"
	"strings"
)

func DeletePolicyByUser(app, user string) {
	policys, err := GetPolicyByUser(app, user)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	if policys == nil {
		return
	}
	if len(util.P.PolicyId) == 0 {
		for _, item := range policys {
			open := strings.Split(item, ">")
			policyId, _ := strconv.Atoi(open[0])
			r, err := restys.R().Delete(fmt.Sprintf(util.Read.Default.Ranger.URL+`/service/public/v2/api/policy/%d`, policyId))
			if err != nil {
				util.Loggrs.Error(err.Error())
				return
			}
			if len(r.Body()) == 0 {
				util.Loggrs.Info("Delete Success >", policyId)
			}
		}
	} else {
		for _, policyId := range strings.Split(util.P.PolicyId, ",") {
			r, err := restys.R().Delete(fmt.Sprintf(util.Read.Default.Ranger.URL+`/service/public/v2/api/policy/%s`, policyId))
			if err != nil {
				util.Loggrs.Error(err.Error())
				return
			}
			if len(r.Body()) == 0 {
				util.Loggrs.Info("Delete Success >", policyId)
			}
		}
	}
}
