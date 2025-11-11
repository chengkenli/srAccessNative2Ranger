/*
 *@author  chengkenli
 *@project srAccessNative2Ranger
 *@package srAccessNative2Ranger
 *@file    main
 *@date    2025/4/23 16:30
 */

package main

import (
	"srAccessNative2Ranger/app"
	_ "srAccessNative2Ranger/init"
	"srAccessNative2Ranger/util"
)

func main() {
	util.Init()
	app.App()
}
