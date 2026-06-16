/*
 *@author  chengkenli
 *@project getu
 *@package ranger
 *@file    def
 *@date    2024/11/27 16:57
 */

package access_ranger

import (
	"fmt"
	"github.com/go-resty/resty/v2"
	"srAccessNative2Ranger/util"
	"strings"
)

var restys *resty.Client

func init() {
	if util.Read.Default.Ranger.Proxy == "" {
		//创建Resty客户端
		restys = resty.New().
			SetLogger(&util.CustomLogger{}).
			SetHeaders(map[string]string{
				"Content-Type": "application/json;charset=utf-8",
				"Accept":       "application/json;charset=utf-8",
			}).SetBasicAuth(util.Read.Default.Ranger.BasicauthUser, util.Read.Default.Ranger.BasicauthPass)
	} else {
		//创建Resty客户端
		restys = resty.New().
			SetProxy(util.Read.Default.Ranger.Proxy).
			SetLogger(&util.CustomLogger{}).
			SetHeaders(map[string]string{
				"Content-Type": "application/json;charset=utf-8",
				"Accept":       "application/json;charset=utf-8",
			}).SetBasicAuth(util.Read.Default.Ranger.BasicauthUser, util.Read.Default.Ranger.BasicauthPass)
	}
}

type policyStructs []struct {
	ID             int    `json:"id"`
	GUID           string `json:"guid"`
	IsEnabled      bool   `json:"isEnabled"`
	Version        int    `json:"version"`
	Service        string `json:"service"`
	Name           string `json:"name"`
	PolicyType     int    `json:"policyType"`
	PolicyPriority int    `json:"policyPriority"`
	Description    string `json:"description"`
	IsAuditEnabled bool   `json:"isAuditEnabled"`
	PolicyItems    []struct {
		Accesses []struct {
			Type      string `json:"type"`
			IsAllowed bool   `json:"isAllowed"`
		} `json:"accesses"`
		Users         []string      `json:"users"`
		Groups        []interface{} `json:"groups"`
		Roles         []interface{} `json:"roles"`
		Conditions    []interface{} `json:"conditions"`
		DelegateAdmin bool          `json:"delegateAdmin"`
	} `json:"policyItems"`
	DenyPolicyItems      []interface{} `json:"denyPolicyItems"`
	AllowExceptions      []interface{} `json:"allowExceptions"`
	DenyExceptions       []interface{} `json:"denyExceptions"`
	DataMaskPolicyItems  []interface{} `json:"dataMaskPolicyItems"`
	RowFilterPolicyItems []interface{} `json:"rowFilterPolicyItems"`
	ServiceType          string        `json:"serviceType"`
	Options              struct {
	} `json:"options"`
	ValiditySchedules []interface{} `json:"validitySchedules"`
	PolicyLabels      []interface{} `json:"policyLabels"`
	ZoneName          string        `json:"zoneName"`
	IsDenyAllElse     bool          `json:"isDenyAllElse"`
	Resources         struct {
		//Catalog
		Catalog struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"catalog"`
		//Database
		Database struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"database"`
		//Table
		Table struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"table"`
		//MaterializedView
		MaterializedView struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"materialized_view"`
		//View
		View struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"view"`
		//Column
		Column struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"column"`
		//GlobalFunction
		GlobalFunction struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"global_function"`
		//Function
		Function struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"function"`
		//MaskingPolicy
		MaskingPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"masking_policy"`
		//StorageVolume
		StorageVolume struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"storage_volume"`
		//FailoverGroup
		FailoverGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"failover_group"`
		//ResourceGroup
		ResourceGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"resource_group"`
		//System
		System struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"system"`
		//RowAccessPolicy
		RowAccessPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"row_access_policy"`
		//Warehouse
		Warehouse struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"warehouse"`
	} `json:"resources"`
}

type policyStructsAll []struct {
	ID             int    `json:"id"`
	GUID           string `json:"guid"`
	IsEnabled      bool   `json:"isEnabled"`
	Version        int    `json:"version"`
	Service        string `json:"service"`
	Name           string `json:"name"`
	PolicyType     int    `json:"policyType"`
	PolicyPriority int    `json:"policyPriority"`
	Description    string `json:"description"`
	IsAuditEnabled bool   `json:"isAuditEnabled"`
	PolicyItems    []struct {
		Accesses []struct {
			Type      string `json:"type"`
			IsAllowed bool   `json:"isAllowed"`
		} `json:"accesses"`
		Users         []string      `json:"users"`
		Groups        []interface{} `json:"groups"`
		Roles         []interface{} `json:"roles"`
		Conditions    []interface{} `json:"conditions"`
		DelegateAdmin bool          `json:"delegateAdmin"`
	} `json:"policyItems"`
	DenyPolicyItems      []interface{} `json:"denyPolicyItems"`
	AllowExceptions      []interface{} `json:"allowExceptions"`
	DenyExceptions       []interface{} `json:"denyExceptions"`
	DataMaskPolicyItems  []interface{} `json:"dataMaskPolicyItems"`
	RowFilterPolicyItems []interface{} `json:"rowFilterPolicyItems"`
	ServiceType          string        `json:"serviceType"`
	Options              struct {
	} `json:"options"`
	ValiditySchedules []interface{} `json:"validitySchedules"`
	PolicyLabels      []interface{} `json:"policyLabels"`
	ZoneName          string        `json:"zoneName"`
	IsDenyAllElse     bool          `json:"isDenyAllElse"`
	Resources         struct {
		//Catalog
		Catalog struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"catalog"`
		//Database
		Database struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"database"`
		//Table
		Table struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"table"`
		//MaterializedView
		MaterializedView struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"materialized_view"`
		//View
		View struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"view"`
		//Column
		Column struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"column"`
		//GlobalFunction
		GlobalFunction struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"global_function"`
		//Function
		Function struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"function"`
		//MaskingPolicy
		MaskingPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"masking_policy"`
		//StorageVolume
		StorageVolume struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"storage_volume"`
		//FailoverGroup
		FailoverGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"failover_group"`
		//ResourceGroup
		ResourceGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"resource_group"`
		//System
		System struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"system"`
		//RowAccessPolicy
		RowAccessPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"row_access_policy"`
		//Warehouse
		Warehouse struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"warehouse"`
	} `json:"resources"`
}

type policyStructSingle struct {
	ID             int    `json:"id"`
	GUID           string `json:"guid"`
	IsEnabled      bool   `json:"isEnabled"`
	Version        int    `json:"version"`
	Service        string `json:"service"`
	Name           string `json:"name"`
	PolicyType     int    `json:"policyType"`
	PolicyPriority int    `json:"policyPriority"`
	Description    string `json:"description"`
	IsAuditEnabled bool   `json:"isAuditEnabled"`
	PolicyItems    []struct {
		Accesses []struct {
			Type      string `json:"type"`
			IsAllowed bool   `json:"isAllowed"`
		} `json:"accesses"`
		Users         []string      `json:"users"`
		Groups        []interface{} `json:"groups"`
		Roles         []interface{} `json:"roles"`
		Conditions    []interface{} `json:"conditions"`
		DelegateAdmin bool          `json:"delegateAdmin"`
	} `json:"policyItems"`
	DenyPolicyItems      []interface{} `json:"denyPolicyItems"`
	AllowExceptions      []interface{} `json:"allowExceptions"`
	DenyExceptions       []interface{} `json:"denyExceptions"`
	DataMaskPolicyItems  []interface{} `json:"dataMaskPolicyItems"`
	RowFilterPolicyItems []interface{} `json:"rowFilterPolicyItems"`
	ServiceType          string        `json:"serviceType"`
	Options              struct {
	} `json:"options"`
	ValiditySchedules []interface{} `json:"validitySchedules"`
	PolicyLabels      []interface{} `json:"policyLabels"`
	ZoneName          string        `json:"zoneName"`
	IsDenyAllElse     bool          `json:"isDenyAllElse"`
	Resources         struct {
		//Catalog
		Catalog struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"catalog"`
		//Database
		Database struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"database"`
		//Table
		Table struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"table"`
		//MaterializedView
		MaterializedView struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"materialized_view"`
		//View
		View struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"view"`
		//Column
		Column struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"column"`
		//GlobalFunction
		GlobalFunction struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"global_function"`
		//Function
		Function struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"function"`
		//MaskingPolicy
		MaskingPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"masking_policy"`
		//StorageVolume
		StorageVolume struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"storage_volume"`
		//FailoverGroup
		FailoverGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"failover_group"`
		//ResourceGroup
		ResourceGroup struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"resource_group"`
		//System
		System struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"system"`
		//RowAccessPolicy
		RowAccessPolicy struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"row_access_policy"`
		//Warehouse
		Warehouse struct {
			Values      []string `json:"values"`
			IsExcludes  bool     `json:"isExcludes"`
			IsRecursive bool     `json:"isRecursive"`
		} `json:"warehouse"`
	} `json:"resources"`
}

// StrInSlice 检查数组中是否存在某个元素
func strInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}

func ReplaceResource(c policyStructSingle, policy string) string {
	//重新组合
	if c.Resources.Catalog.Values == nil {
		policy = sourceRep("catalog", policy)
	}
	if c.Resources.Database.Values == nil {
		policy = sourceRep("database", policy)
	}
	if c.Resources.Table.Values == nil {
		policy = sourceRep("table", policy)
	}
	if c.Resources.MaterializedView.Values == nil {
		policy = sourceRep("materialized_view", policy)
	}
	if c.Resources.View.Values == nil {
		policy = sourceRep("view", policy)
	}
	if c.Resources.Column.Values == nil {
		policy = sourceRep("column", policy)
	}
	if c.Resources.GlobalFunction.Values == nil {
		policy = sourceRep("global_function", policy)
	}
	if c.Resources.Function.Values == nil {
		policy = sourceRep("function", policy)
	}
	if c.Resources.MaskingPolicy.Values == nil {
		policy = sourceRep("masking_policy", policy)
	}
	if c.Resources.StorageVolume.Values == nil {
		policy = sourceRep("storage_volume", policy)
	}
	if c.Resources.FailoverGroup.Values == nil {
		policy = sourceRep("failover_group", policy)
	}
	if c.Resources.ResourceGroup.Values == nil {
		policy = sourceRep("resource_group", policy)
	}
	if c.Resources.System.Values == nil {
		policy = sourceRep("system", policy)
	}
	if c.Resources.RowAccessPolicy.Values == nil {
		policy = sourceRep("row_access_policy", policy)
	}
	if c.Resources.Warehouse.Values == nil {
		policy = sourceRep("warehouse", policy)
	}
	return policy
}

func sourceRep(sign, policy string) string {
	length := len(strings.Split(policy, `{"values":null,"isExcludes":false,"isRecursive":false}`))
	if length == 2 {
		if strings.Contains(policy, "false},") {
			policy = strings.NewReplacer(
				fmt.Sprintf(`"%s":{"values":null,"isExcludes":false,"isRecursive":false},`, sign), "",
			).Replace(policy)
		} else {
			policy = strings.NewReplacer(
				fmt.Sprintf(`"%s":{"values":null,"isExcludes":false,"isRecursive":false}`, sign), "",
			).Replace(policy)
		}
	} else {
		policy = strings.NewReplacer(
			fmt.Sprintf(`"%s":{"values":null,"isExcludes":false,"isRecursive":false},`, sign), "",
		).Replace(policy)
	}
	return policy
}
