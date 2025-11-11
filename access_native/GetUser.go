/*
 *@author  chengkenli
 *@project getu
 *@package app
 *@file    user
 *@date    2024/7/9 15:41
 */

package access_native

import (
	"fmt"
	"github.com/fatih/color"
	"sort"
	"srAccessNative2Ranger/conn"
	"srAccessNative2Ranger/tools"
	"srAccessNative2Ranger/util"
	"strings"
)

func GetUser(app, user string) {
	db, err := conn.StarRocks(app)
	if err != nil {
		util.Loggrs.Error(err.Error())
		return
	}
	var m []map[string]interface{}
	r := db.Raw("show grants for " + strings.ToLower(user)).Scan(&m)
	if r.Error != nil {
		util.Loggrs.Error(r.Error.Error())
	}
	if m == nil {
		return
	}
	c := color.New()

	fmt.Println()
	fmt.Println(c.Add(color.FgHiCyan).Sprint("Native"))
	fmt.Println(tools.GetNickName(app))
	fmt.Println()
	switch tools.Version(db) {
	case 2.1, 2.2:
		for _, m2 := range m {
			fmt.Println(fmt.Sprintf("%-18s : %s", "App", app))
			fmt.Println(fmt.Sprintf("%-18s : %s", "User", strings.ToLower(user)))
			fmt.Println(fmt.Sprintf("%-18s : %v", "AuthPlugin", m2["AuthPlugin"]))
			fmt.Println(fmt.Sprintf("%-18s : %v", "Roles", m2["GlobalPrivs"]))
			fmt.Println(fmt.Sprintf("%-18s : ", "Databases"))
			if m2["DatabasePrivs"] != nil {
				for i, s := range strings.Split(strings.NewReplacer("default_cluster:", "", "  (false)", "").Replace(m2["DatabasePrivs"].(string)), ";") {
					n := strings.Split(s, ":")
					fmt.Println(fmt.Sprintf("%-21s%03d %-70s %-10s", " ", i, strings.ReplaceAll(n[0], " ", ""), strings.ReplaceAll(n[1], "_priv", "")))
				}
			}
			fmt.Println(fmt.Sprintf("%-18s : ", "Tables"))
			if m2["TablePrivs"] != nil {
				for i, s := range strings.Split(strings.NewReplacer("default_cluster:", "", "  (false)", "").Replace(m2["TablePrivs"].(string)), ";") {
					n := strings.Split(s, ":")
					fmt.Println(fmt.Sprintf("%-21s%03d %-70s %-10s", " ", i, strings.ReplaceAll(n[0], " ", ""), strings.ReplaceAll(n[1], "_priv", "")))
				}
			}
			fmt.Println(fmt.Sprintf("%-18s : ", "Materialized"))
			fmt.Println(fmt.Sprintf("%-18s : ", "Views"))
		}
	case 2.5:
		for _, m2 := range m {
			fmt.Println(fmt.Sprintf("%-18s : %s", "App", app))
			fmt.Println(fmt.Sprintf("%-18s : %s", "User", strings.ToLower(user)))
			fmt.Println(fmt.Sprintf("%-18s : %v", "AuthPlugin", ""))
			fmt.Println(fmt.Sprintf("%-18s : %v", "Roles", ""))
			fmt.Println(fmt.Sprintf("%-18s : ", "Databases"))
			for i, s := range strings.Split(m2["Grants"].(string), "\n") {
				data := strings.Split(s, "ON")
				schema := strings.Split(data[1], "TO")[0]
				grant := strings.NewReplacer("GRANT ", "").Replace(data[0])
				if strings.Contains(schema, ".*") {
					fmt.Println(fmt.Sprintf("%-21s%03d %-70s %-10s", " ", i, strings.ReplaceAll(schema, " ", ""), strings.ReplaceAll(grant, " ", "")))
				}
			}
			fmt.Println(fmt.Sprintf("%-18s : ", "Tables"))
			for i, s := range strings.Split(m2["Grants"].(string), "\n") {
				data := strings.Split(s, "ON")
				schema := strings.Split(data[1], "TO")[0]
				grant := strings.NewReplacer("GRANT ", "").Replace(data[0])
				if !strings.Contains(schema, ".*") {
					fmt.Println(fmt.Sprintf("%-21s%03d %-70s %-10s", " ", i, strings.ReplaceAll(schema, " ", ""), strings.ReplaceAll(grant, " ", "")))
				}
			}
			fmt.Println(fmt.Sprintf("%-18s : ", "Materialized"))
			fmt.Println(fmt.Sprintf("%-18s : ", "Views"))
		}
	case 3.0, 3.1, 3.2, 3.3:
		fmt.Println(fmt.Sprintf("%-18s : %s", "App", app))
		fmt.Println(fmt.Sprintf("%-18s : %s", "User", strings.ToLower(user)))

		var auth map[string]interface{}
		r := db.Raw("SHOW AUTHENTICATION FOR " + strings.ToLower(user)).Scan(&auth)
		if r.Error != nil {
			util.Loggrs.Error(r.Error.Error())
		}
		var authname string
		c := color.New()
		switch auth["AuthPlugin"].(string) {
		case "AUTHENTICATION_LDAP_SIMPLE":
			authname = c.Add(color.FgHiGreen).Sprint(auth["AuthPlugin"].(string))
		case "MYSQL_NATIVE_PASSWORD":
			authname = c.Add(color.FgHiYellow).Sprint(auth["AuthPlugin"].(string))
		}
		fmt.Println(fmt.Sprintf("%-18s : %v", "AuthPlugin", authname))

		var database, table, materialized, view, role, masking, row_access []string
		for _, m2 := range m {
			c := color.New()
			var catalog string
			if m2["Catalog"] == nil {
				catalog = c.Add(color.FgHiBlue).Sprint("[default_catalog]")
			} else {
				catalog = m2["Catalog"].(string)
			}
			td := strings.Split(m2["Grants"].(string), " TO ")[0]
			if strings.Contains(td, "'") {
				role = append(role, strings.NewReplacer("'", "", "GRANT ", "").Replace(td))
				continue
			}
			data := strings.Split(strings.Split(m2["Grants"].(string), " TO ")[0], " ON ")
			grant := strings.NewReplacer("GRANT ", "", ", ", ",").Replace(data[0])

			/*set catalog检查*/
			if strings.Contains(strings.Join(data, ","), "ALL CATALOGS") {
				fmt.Println(fmt.Sprintf("%-18s : %s", "Catalog", c.Add(color.FgHiGreen).Sprint(grant)))
			}
			/*库表归类*/
			if strings.Contains(data[1], "DATABASE") && !strings.Contains(data[1], "MATERIALIZED") && !strings.Contains(data[1], "VIEWS") {
				d := strings.Split(data[1], " ")
				database = append(database, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}
			if strings.Contains(data[1], "TABLE") {
				d := strings.Split(data[1], " ")
				table = append(table, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}
			if strings.Contains(data[1], "MATERIALIZED") {
				d := strings.Split(data[1], " ")
				materialized = append(materialized, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}
			if strings.Contains(data[1], "VIEW") || strings.Contains(data[1], "VIEWS") {
				d := strings.Split(data[1], " ")
				view = append(view, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}
			if strings.Contains(data[1], "ROW ACCESS POLICY") || strings.Contains(data[1], "ROW ACCESS POLICY") {
				d := strings.Split(data[1], " ")
				row_access = append(row_access, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}
			if strings.Contains(data[1], "MASKING") || strings.Contains(data[1], "MASKING") {
				d := strings.Split(data[1], " ")
				masking = append(masking, fmt.Sprintf("%s|%s|%s", catalog, d[len(d)-1], grant))
				continue
			}

		}

		var sign string
		rolename := strings.Join(role, "")
		if strings.Contains(rolename, "TD_R") && strings.Contains(rolename, "TD_ADHOC_R") {
			sign = fmt.Sprintf("%s - (%s)", strings.Join(role, ""), c.Add(color.FgHiBlue).Sprint("teradata"))
		}
		if strings.Contains(rolename, "root") || strings.Contains(rolename, "admin") {
			sign = fmt.Sprintf("%s - (%s)", strings.Join(role, ""), c.Add(color.FgHiRed).Sprint("admin"))
		}
		fmt.Println(fmt.Sprintf("%-18s : %v", "Roles", sign))
		/*指标归类展示*/
		fmt.Println(fmt.Sprintf("%-18s : ", "Databases"))
		sort.Strings(database)
		for i, s := range database {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Materialized"))
		sort.Strings(materialized)
		for i, s := range materialized {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Views"))
		sort.Strings(view)
		for i, s := range view {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "Tables"))
		sort.Strings(table)
		for i, s := range table {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "ROW_ACCESS"))
		sort.Strings(row_access)
		for i, s := range row_access {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
		fmt.Println(fmt.Sprintf("%-18s : ", "MASKING"))
		sort.Strings(masking)
		for i, s := range masking {
			d := strings.Split(s, "|")
			fmt.Println(fmt.Sprintf("%-21s%03d %-27s%-57s %-10s", " ", i, d[0], strings.ReplaceAll(d[1], " ", ""), d[2]))
		}
	}
	fmt.Println()
}
