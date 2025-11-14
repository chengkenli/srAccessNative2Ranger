/*
 *@author  chengkenli
 *@project getu
 *@package ranger
 *@file    GetPolicy
 *@date    2024/11/27 16:51
 */

package access_ranger

import (
	"encoding/json"
	"fmt"
	"github.com/fatih/color"
	"sort"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
	"strings"
)

func GetPolicy(app, user string) {
	//创建Resty客户端
	response, err := restys.R().Get(fmt.Sprintf(util.Read.Default.Ranger.URL+"/service/public/v2/api/service/%s/policy", app))
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}

	var b policyStructs
	err = json.Unmarshal(response.Body(), &b)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	var database, table, materialized, view, groups []string
	var Warehouse, GlobalFunction, Function, MaskingPolicy, StorageVolume, ResourceGroup, System, RowAccessPolicy []string
	//explain

	for _, item := range b {
		policyName := fmt.Sprintf("%d/%s", item.ID, item.Name)
		var exist int
		var accs []string
		for _, policyItem := range item.PolicyItems {
			//判断账号是否存在
			if strInSlice(user, policyItem.Users) {
				exist = 1
				groups = append(groups, fmt.Sprintf("%v", policyItem.Groups))
				//accesses
				for _, access := range policyItem.Accesses {
					accs = append(accs, strings.ToUpper(access.Type))
				}
			}
		}
		if accs == nil {
			continue
		}
		if exist == 1 {
			//role
			//catalog
			catalog := strings.Join(item.Resources.Catalog.Values, ",")
			c := color.New()
			if len(catalog) == 0 {
				catalog = c.Add(color.FgHiBlue).Sprint("[default_catalog]")
			} else {
				switch catalog {
				case "default_catalog":
					catalog = c.Add(color.FgHiBlue).Sprint("[default_catalog]")
				case "hive":
					catalog = c.Add(color.FgHiYellow).Sprint("[hive]")
				case "iceberg":
					catalog = c.Add(color.FgHiMagenta).Sprint("[iceberg]")
				case "srapp":
					catalog = c.Add(color.FgHiCyan).Sprint("[srapp]")
				case "sradhoc":
					catalog = c.Add(color.FgHiCyan).Sprint("[sradhoc]")
				default:
					catalog = c.Add(color.FgHiWhite).Sprint(fmt.Sprintf("[%s]", catalog))
				}
			}
			//system
			if item.Resources.System.Values != nil {
				System = append(System, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.System.Values, strings.Join(accs, ","), policyName))
			}
			//warehouse
			if item.Resources.Warehouse.Values != nil {
				Warehouse = append(Warehouse, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.Warehouse.Values, strings.Join(accs, ","), policyName))
			}
			//globalfunction
			if item.Resources.GlobalFunction.Values != nil {
				GlobalFunction = append(GlobalFunction, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.GlobalFunction.Values, strings.Join(accs, ","), policyName))
			}
			//function
			if item.Resources.Function.Values != nil {
				Function = append(Function, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.Function.Values, strings.Join(accs, ","), policyName))
			}
			//maskingpolicy
			if item.Resources.MaskingPolicy.Values != nil {
				MaskingPolicy = append(MaskingPolicy, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.MaskingPolicy.Values, strings.Join(accs, ","), policyName))
			}
			//storagevolume
			if item.Resources.StorageVolume.Values != nil {
				StorageVolume = append(StorageVolume, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.StorageVolume.Values, strings.Join(accs, ","), policyName))
			}
			//resourcegroup
			if item.Resources.ResourceGroup.Values != nil {
				ResourceGroup = append(ResourceGroup, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.ResourceGroup.Values, strings.Join(accs, ","), policyName))
			}
			//rowaccesspolicy
			if item.Resources.RowAccessPolicy.Values != nil {
				RowAccessPolicy = append(RowAccessPolicy, fmt.Sprintf("%s|%s|%s|%s", c.Add(color.FgHiRed).Sprint("[*]"), item.Resources.RowAccessPolicy.Values, strings.Join(accs, ","), policyName))
			}
			//database
			if item.Resources.Database.Values != nil && strings.Join(item.Resources.Table.Values, ",") == "*" || item.Resources.Table.Values == nil {
				for _, db := range item.Resources.Database.Values {
					if strings.Contains(db, util.Read.Default.Ranger.Mark) {
						continue
					}
					schema := db
					database = append(database, fmt.Sprintf("%s|%s|%s|%s", catalog, schema, strings.Join(accs, ","), policyName))
				}
			}
			//table
			if item.Resources.Table.Values != nil {
				for _, db := range item.Resources.Database.Values {
					if strings.Contains(db, util.Read.Default.Ranger.Mark) {
						continue
					}
					for _, tb := range item.Resources.Table.Values {
						if strings.Contains(tb, util.Read.Default.Ranger.Mark) {
							continue
						}
						schema := fmt.Sprintf("%s.%s", db, tb)
						table = append(table, fmt.Sprintf("%s|%s|%s|%s", catalog, schema, strings.Join(accs, ","), policyName))
					}
				}
			}
			//materialized
			if item.Resources.MaterializedView.Values != nil {
				for _, db := range item.Resources.Database.Values {
					if strings.Contains(db, util.Read.Default.Ranger.Mark) {
						continue
					}
					for _, tb := range item.Resources.MaterializedView.Values {
						if strings.Contains(tb, util.Read.Default.Ranger.Mark) {
							continue
						}
						schema := fmt.Sprintf("%s.%s", db, tb)
						materialized = append(materialized, fmt.Sprintf("%s|%s|%s|%s", catalog, schema, strings.Join(accs, ","), policyName))
					}
				}
			}
			//view
			if item.Resources.View.Values != nil {
				for _, db := range item.Resources.Database.Values {
					if strings.Contains(db, util.Read.Default.Ranger.Mark) {
						continue
					}
					for _, tb := range item.Resources.View.Values {
						if strings.Contains(tb, util.Read.Default.Ranger.Mark) {
							continue
						}
						schema := fmt.Sprintf("%s.%s", db, tb)
						view = append(view, fmt.Sprintf("%s|%s|%s|%s", catalog, schema, strings.Join(accs, ","), policyName))
					}
				}
			}
		}
		//如果存在
	}
	//main
	c := color.New()

	fmt.Println()
	fmt.Println(c.Add(color.FgHiCyan).Sprint("Ranger"))
	fmt.Println(tools.GetNickName(app))
	fmt.Println()

	fmt.Println(fmt.Sprintf("%-18s : %s", "App", app))
	fmt.Println(fmt.Sprintf("%-18s : %s", "User", strings.ToLower(user)))
	fmt.Println(fmt.Sprintf("%-18s : %v", "AuthPlugin", c.Add(color.FgHiGreen).Sprint("Ranger")))

	var sign string
	rolename := strings.Join(groups, "")
	if strings.Contains(rolename, "TD_R") && strings.Contains(rolename, "TD_ADHOC_R") {
		sign = fmt.Sprintf("%s - (%s)", strings.Join(groups, ""), c.Add(color.FgHiBlue).Sprint("teradata"))
	}
	if strings.Contains(rolename, "root") || strings.Contains(rolename, "admin") {
		sign = fmt.Sprintf("%s - (%s)", strings.Join(groups, ""), c.Add(color.FgHiRed).Sprint("admin"))
	}
	fmt.Println(fmt.Sprintf("%-18s : %v", "Groups", sign))
	/////////////////////////////////////////
	/*指标归类展示*/
	fmt.Println(fmt.Sprintf("%-18s : ", "System"))
	sort.Strings(tools.FilterSlice(System))
	for i, s := range tools.FilterSlice(System) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Warehouse"))
	sort.Strings(tools.FilterSlice(Warehouse))
	for i, s := range tools.FilterSlice(Warehouse) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "GlobalFunction"))
	sort.Strings(tools.FilterSlice(GlobalFunction))
	for i, s := range tools.FilterSlice(GlobalFunction) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Function"))
	sort.Strings(tools.FilterSlice(Function))
	for i, s := range tools.FilterSlice(Function) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "MaskingPolicy"))
	sort.Strings(tools.FilterSlice(MaskingPolicy))
	for i, s := range tools.FilterSlice(MaskingPolicy) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "StorageVolume"))
	sort.Strings(tools.FilterSlice(StorageVolume))
	for i, s := range tools.FilterSlice(StorageVolume) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "ResourceGroup"))
	sort.Strings(tools.FilterSlice(ResourceGroup))
	for i, s := range tools.FilterSlice(ResourceGroup) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "RowAccessPolicy"))
	sort.Strings(tools.FilterSlice(RowAccessPolicy))
	for i, s := range tools.FilterSlice(RowAccessPolicy) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-21s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}

	/////////////////////////////////////////////
	if System != nil && tools.ContainsAlnum(database) {
		fmt.Println(fmt.Sprintf("%-18s : ", "Databases"))
		sort.Strings(tools.FilterSlice(database))
		for i, s := range tools.FilterSlice(database) {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-16s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Tables"))
		sort.Strings(tools.FilterSlice(table))
		for i, s := range tools.FilterSlice(table) {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-16s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Materialized"))
		sort.Strings(tools.FilterSlice(materialized))
		for i, s := range tools.FilterSlice(materialized) {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-16s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Views"))
		sort.Strings(tools.FilterSlice(view))
		for i, s := range tools.FilterSlice(view) {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-16s%-10s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
		}
		return
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Databases"))
	sort.Strings(tools.FilterSlice(database))
	for i, s := range tools.FilterSlice(database) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-36s%-57s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Tables"))
	sort.Strings(tools.FilterSlice(table))
	for i, s := range tools.FilterSlice(table) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-36s%-57s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Materialized"))
	sort.Strings(tools.FilterSlice(materialized))
	for i, s := range tools.FilterSlice(materialized) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-36s%-57s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}
	fmt.Println(fmt.Sprintf("%-18s : ", "Views"))
	sort.Strings(tools.FilterSlice(view))
	for i, s := range tools.FilterSlice(view) {
		d := strings.Split(s, "|")
		fmt.Println(fmt.Sprintf("%-21s%03d %-36s%-57s %-40s (%s)", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2], d[3]))
	}

	fmt.Println()
}
