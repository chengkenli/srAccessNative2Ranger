/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package app
 *@file    main
 *@date    2025/4/23 16:36
 */

package app

import (
	"fmt"
	"github.com/go-resty/resty/v2"
	"srAccessNative2Ranger/access_native"
	"srAccessNative2Ranger/access_ranger"
	"srAccessNative2Ranger/conn"
	"srAccessNative2Ranger/mutual"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
)

func App() {
	//集群内部权限互转
	if len(util.P.Mutual) != 0 {
		mutual.Mutual()
		return
	}

	source, err := conn.StarRocks(util.P.Source)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	if tools.AccessControl(source) == "ranger" && util.P.User != "" && util.P.PolicyId != "" && !util.P.Delete {
		access_ranger.GetPolicyByUser(util.P.Source, util.P.User)
		return
	}
	if tools.AccessControl(source) == "ranger" && util.P.User != "" && util.P.List {
		access_ranger.GetPolicyByUser(util.P.Source, util.P.User)
		return
	}
	if tools.AccessControl(source) == "ranger" && util.P.User != "" && util.P.Delete {
		access_ranger.DeletePolicyByUser(util.P.Source, util.P.User)
		return
	}

	if util.P.Target == "" {
		switch tools.AccessControl(source) {
		case "native":
			access_native.GetUser(util.P.Source, util.P.User)
		case "ranger":
			access_ranger.GetPolicy(util.P.Source, util.P.User)
		}
		return
	}

	/////////////////////////////////////////////////////////////////////////
	/////////////////////////////////////////////////////////////////////////
	/////////////////////////////////////////////////////////////////////////
	/////////////////////////////////////////////////////////////////////////

	target, err := conn.StarRocks(util.P.Target)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	// 当源端是native，并且目标是ranger，最后提交了执行按钮时，转换
	if tools.AccessControl(source) == "native" && tools.AccessControl(target) == "ranger" {
		access_native.GetUser(util.P.Source, util.P.User)
		fmt.Println("=============================================")
		access_ranger.GetPolicy(util.P.Target, util.P.User)
		// 执行转移
		if util.P.Exec {
			access := access_native.GetAccess(source, util.P.Target, util.P.User)
			for i, item := range access {
				//创建Resty客户端
				_, err := resty.New().
					SetLogger(&util.CustomLogger{}).
					R().
					SetHeaders(map[string]string{
						"Content-Type": "application/json;charset=utf-8",
						"X-StarRocks":  util.AesEncrypt(util.Read.Default.Token, util.Read.Default.Enckey),
					}).SetBody(item).
					Post(util.Read.Default.URL + util.Read.Default.RangerAPI)
				if err != nil {
					util.Loggrs.Error(err.Error())
					return
				}
				fmt.Println("Ok > ", i, item)
			}
			fmt.Println("Success.")
		}
		return
	}

	// 当源端是ranger，并且目标是native，最后提交了执行按钮时，转换
	if tools.AccessControl(source) == "ranger" && tools.AccessControl(target) == "native" {
		access_ranger.GetPolicy(util.P.Source, util.P.User)
		fmt.Println("=============================================")
		access_native.GetUser(util.P.Target, util.P.User)
		// 执行转移
		if util.P.Exec {
			tools.FindtoUser(target, util.P.User)
			access := access_ranger.GetAccess(util.P.Source, util.P.Target, util.P.User)
			for i, item := range access {
				//创建Resty客户端
				_, err := resty.New().
					SetLogger(&util.CustomLogger{}).
					R().
					SetHeaders(map[string]string{
						"Content-Type": "application/json;charset=utf-8",
						"X-StarRocks":  util.AesEncrypt(util.Read.Default.Token, util.Read.Default.Enckey),
					}).SetBody(item).
					Post(util.Read.Default.URL + util.Read.Default.NativeAPI)
				if err != nil {
					util.Loggrs.Error(err.Error())
					return
				}
				fmt.Println("Ok > ", i, item)
			}
			fmt.Println("Success.")
		}
		return
	}

	if tools.AccessControl(source) == "native" && tools.AccessControl(target) == "native" {
		access_native.GetUser(util.P.Source, util.P.User)
		fmt.Println("=============================================")
		access_native.GetUser(util.P.Target, util.P.User)
	}
}
