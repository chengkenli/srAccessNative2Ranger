/*
 *@author  chengkenli
 *@project StarRocksQueris
 *@package util
 *@file    conf
 *@date    2024/8/7 14:42
 */

package util

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/fatih/color"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
)

func usage() {
	fmt.Printf("\nUsage: %s [-s adhoc] [-h]\n\nOptions:\naccess native ranger权限互转工具\n\n", filepath.Base(os.Args[0]))
	flag.PrintDefaults()
	fmt.Println()
}

func init() {
	execDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	defaultConf := fmt.Sprintf("%s/.%s.yaml", execDir, filepath.Base(os.Args[0]))

	c := color.New()
	flag.StringVar(&P.Conf, "c", defaultConf, "conf file")
	flag.BoolVar(&P.Help, "h", false, "show help information")
	flag.StringVar(&P.Source, "s", "", c.Add(color.FgHiGreen).Sprint("source app?"))
	flag.StringVar(&P.Target, "t", "", c.Add(color.FgHiGreen).Sprint("target app?"))
	flag.StringVar(&P.User, "u", "", c.Add(color.FgHiWhite).Sprint("user"))
	flag.BoolVar(&P.Exec, "r", false, c.Add(color.FgHiYellow).Sprint("access convert?"))
	flag.BoolVar(&P.Delete, "d", false, "delete policys? or delete policyId?")
	flag.BoolVar(&P.List, "l", false, "list policys")
	flag.StringVar(&P.PolicyId, "id", "", "action policyId")
	flag.StringVar(&P.Mutual, "m", "", fmt.Sprintf("internal:\n[ranger] > [native]: %s\n[native] > [ranger]: %s",
		c.Add(color.FgHiGreen).Sprint("ranger,native"),
		c.Add(color.FgHiGreen).Sprint("native,ranger"),
	))

	flag.Parse()
	flag.Usage = usage

	if P.Help || len(P.Source) == 0 {
		flag.Usage()
		os.Exit(-1)
	}
	paths, name := filepath.Split(P.Conf)
	Config = viper.New()
	Config.SetConfigFile(fmt.Sprintf("%s%s", paths, name))
	if err := Config.ReadInConfig(); err != nil {
		fmt.Println(err.Error())
	}
	Logrus()
	// 读取配置文件所有内容放入内存
	marshal, err := json.Marshal(Config.AllSettings())
	if err != nil {
		Loggrs.Error(err.Error())
	}
	err = json.Unmarshal(marshal, &Read)
	if err != nil {
		Loggrs.Error(err.Error())
	}
	// auth metadb
	Instglobal.vaild <- struct{}{}
	// send begin channel
	Instglobal.Begin <- struct{}{}
}

func Init() {

}
