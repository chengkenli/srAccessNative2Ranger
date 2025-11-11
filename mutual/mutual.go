/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package mutual
 *@file    mutual
 *@date    2025/4/24 17:34
 */

package mutual

import (
    "fmt"
    "github.com/go-resty/resty/v2"
    "srAccessNative2Ranger/access_native"
    "srAccessNative2Ranger/access_ranger"
    "srAccessNative2Ranger/conn"
    "srAccessNative2Ranger/tools"
    "srAccessNative2Ranger/util"
)

func Mutual() {
    db, err := conn.StarRocks(util.P.Source)
    if err != nil {
        util.Loggrs.Error(err.Error())
        return
    }
    switch util.P.Mutual {
    case "ranger,native":
        tools.FindtoUser(db, util.P.User)
        access := access_ranger.GetAccess(util.P.Source, util.P.Source, util.P.User)
        fmt.Println()
        for i, item := range access {
            //创建Resty客户端
            r, err := resty.New().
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
            fmt.Println(string(r.Body()))
        }
        fmt.Println("Success.")
    case "native,ranger":
        access := access_native.GetAccess(db, util.P.Source, util.P.User)
        for i, item := range access {
            //创建Resty客户端
            response, err := resty.New().
                SetLogger(&util.CustomLogger{}).
                R().
                SetHeaders(map[string]string{
                    "Content-Type": "application/json;charset=utf-8",
                    "X-StarRocks":  util.Read.Default.Token,
                }).SetBody(item).
                Post(util.Read.Default.URL + util.Read.Default.RangerAPI)
            if err != nil {
                util.Loggrs.Error(err.Error())
                return
            }
            if response.StatusCode() != 200 {
                fmt.Println("Failed > ", i, string(response.Body()))
                continue
            }
            fmt.Println("Ok > ", i, item)
        }
        fmt.Println("Success.")
    }
}
