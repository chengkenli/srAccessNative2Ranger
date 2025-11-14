/*
 *@author  chengkenli
 *@project StarRocksQueris
 *@package util
 *@file    def
 *@date    2024/8/7 14:44
 */

package util

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type CustomLogger struct{}

func (l *CustomLogger) Errorf(format string, v ...interface{}) {}
func (l *CustomLogger) Warnf(format string, v ...interface{})  {} // 忽略 WARN
func (l *CustomLogger) Debugf(format string, v ...interface{}) {}

var (
	Config   *viper.Viper
	Loggrs   *logrus.Logger
	P        ArvgParms
	MetaLink []map[string]interface{}
	Read     ReadInConf
)

type ArvgParms struct {
	Conf     string
	Help     bool
	Source   string
	Target   string
	User     string
	Exec     bool
	Delete   bool
	List     bool
	PolicyId string
	Mutual   string
}

type RangerHost struct {
	Server string
	Access string
	Secret string
}

type SetPolicy struct {
	App        string `json:"starrocks"`
	Catalog    string `json:"catalog"`
	User       string `json:"user"`
	Table      string `json:"table"`
	Permission string `json:"permission"`
	Revoke     bool   `json:"revoke"`
	Comment    string `json:"comment"`
}

// ReadInConf 配置文件变量全局化
type ReadInConf struct {
	Metadb struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Base     string `json:"base"`
	} `json:"metadb"`
	Default struct {
		URL       string   `json:"url"`
		Enckey    string   `json:"enckey"`
		Token     string   `json:"token"`
		NativeAPI string   `json:"native_api"`
		RangerAPI string   `json:"ranger_api"`
		SkipLabel []string `json:"skip_label"`
		Ranger    struct {
			URL           string `json:"url"`
			Proxy         string `json:"proxy"`
			BasicauthUser string `json:"basicauth_user"`
			BasicauthPass string `json:"basicauth_pass"`
			Mark          string `json:"mark"`
		} `json:"ranger"`
	} `json:"default"`
}
