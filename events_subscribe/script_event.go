package events_subscribe

import (
	"fmt"
	"strings"
	"time"

	"jihulab.com/linksaas/proto-gen-go/events/events_script"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func genSysPermStr(sysPerm *events_script.SysPermission) string {
	tmpList := []string{}
	if sysPerm.AllowHostname {
		tmpList = append(tmpList, "hostname")
	}
	if sysPerm.AllowNetworkInterfaces {
		tmpList = append(tmpList, "networkInterfaces")
	}
	if sysPerm.AllowLoadavg {
		tmpList = append(tmpList, "loadavg")
	}
	if sysPerm.AllowGetUid {
		tmpList = append(tmpList, "uid")
	}
	if sysPerm.AllowGetGid {
		tmpList = append(tmpList, "gid")
	}
	if sysPerm.AllowOsRelease {
		tmpList = append(tmpList, "osRelease")
	}
	if sysPerm.AllowSystemMemoryInfo {
		tmpList = append(tmpList, "systemMemoryInfo")
	}
	if len(tmpList) == 0 {
		return "无"
	}
	return strings.Join(tmpList, ",")
}

func genEnvParamDefStr(defList []*events_script.EnvParamDef) string {
	tmpList := []string{}
	for _, defItem := range defList {
		tmpList = append(tmpList, defItem.EnvName)
	}
	if len(tmpList) == 0 {
		return "无"
	}
	return strings.Join(tmpList, ",")
}

func genEnvParamStr(paramList []*events_script.EnvParam) string {
	tmpList := []string{}
	for _, param := range paramList {
		tmpList = append(tmpList, fmt.Sprintf("%s=%s", param.EnvName, param.EnvValue))
	}
	if len(tmpList) == 0 {
		return "无"
	}
	return strings.Join(tmpList, ",")
}

func processScriptEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createScriptSuiteEvent := &events_script.CreateScriptSuiteEvent{}
	if event.EventData.MessageIs(createScriptSuiteEvent) {
		err = event.EventData.UnmarshalTo(createScriptSuiteEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建脚本套件 %s。", event.UserDisplayName, event.ProjectName, createScriptSuiteEvent.ScriptSuiteName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeScriptSuiteEvent := &events_script.RemoveScriptSuiteEvent{}
	if event.EventData.MessageIs(removeScriptSuiteEvent) {
		err = event.EventData.UnmarshalTo(removeScriptSuiteEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除脚本套件 %s。", event.UserDisplayName, event.ProjectName, removeScriptSuiteEvent.ScriptSuiteName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateScriptSuiteNameEvent := &events_script.UpdateScriptSuiteNameEvent{}
	if event.EventData.MessageIs(updateScriptSuiteNameEvent) {
		err = event.EventData.UnmarshalTo(updateScriptSuiteNameEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件名称 %s(原名称 %s)。", event.UserDisplayName, event.ProjectName,
			updateScriptSuiteNameEvent.NewName, updateScriptSuiteNameEvent.OldName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEnvPermEvent := &events_script.UpdateEnvPermEvent{}
	if event.EventData.MessageIs(updateEnvPermEvent) {
		err = event.EventData.UnmarshalTo(updateEnvPermEvent)
		if err != nil {
			return false, err
		}
		oldPerm := fmt.Sprintf("访问全部环境变量:%v", updateEnvPermEvent.OldPerm.AllowAll)
		if !updateEnvPermEvent.OldPerm.AllowAll && len(updateEnvPermEvent.OldPerm.EnvList) > 0 {
			oldPerm = oldPerm + fmt.Sprintf(",可访问环境变量:%s", strings.Join(updateEnvPermEvent.OldPerm.EnvList, ","))
		}
		newPerm := fmt.Sprintf("访问全部环境变量:%v", updateEnvPermEvent.NewPerm.AllowAll)
		if !updateEnvPermEvent.NewPerm.AllowAll && len(updateEnvPermEvent.NewPerm.EnvList) > 0 {
			newPerm = newPerm + fmt.Sprintf(",可访问环境变量:%s", strings.Join(updateEnvPermEvent.NewPerm.EnvList, ","))
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 环境变量访问权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateEnvPermEvent.ScriptSuiteName, oldPerm, newPerm)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateSysPermEvent := &events_script.UpdateSysPermEvent{}
	if event.EventData.MessageIs(updateSysPermEvent) {
		err = event.EventData.UnmarshalTo(updateSysPermEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 系统信息访问权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateSysPermEvent.ScriptSuiteName, genSysPermStr(updateSysPermEvent.OldPerm), genSysPermStr(updateSysPermEvent.NewPerm))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateNetPermEvent := &events_script.UpdateNetPermEvent{}
	if event.EventData.MessageIs(updateNetPermEvent) {
		err = event.EventData.UnmarshalTo(updateNetPermEvent)
		if err != nil {
			return false, err
		}
		oldPerm := fmt.Sprintf("访问全部网络:%v", updateNetPermEvent.OldPerm.AllowAll)
		if !updateNetPermEvent.OldPerm.AllowAll && len(updateNetPermEvent.OldPerm.AddrList) > 0 {
			oldPerm = oldPerm + fmt.Sprintf(",可访问网络:%s", strings.Join(updateNetPermEvent.OldPerm.AddrList, ","))
		}
		if !updateNetPermEvent.OldPerm.AllowAll {
			oldPerm = oldPerm + fmt.Sprintf(",更新可变内容块:%v", updateNetPermEvent.OldPerm.AllowVcUpdate)
		}
		newPerm := fmt.Sprintf("访问全部网络:%v", updateNetPermEvent.NewPerm.AllowAll)
		if !updateNetPermEvent.NewPerm.AllowAll && len(updateNetPermEvent.NewPerm.AddrList) > 0 {
			newPerm = newPerm + fmt.Sprintf(",可访问网络:%s", strings.Join(updateNetPermEvent.NewPerm.AddrList, ","))
		}
		if !updateNetPermEvent.NewPerm.AllowAll {
			newPerm = newPerm + fmt.Sprintf(",更新可变内容块:%v", updateNetPermEvent.NewPerm.AllowVcUpdate)
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 网络访问权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateNetPermEvent.ScriptSuiteName, oldPerm, newPerm)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateReadPermEvent := &events_script.UpdateReadPermEvent{}
	if event.EventData.MessageIs(updateReadPermEvent) {
		err = event.EventData.UnmarshalTo(updateReadPermEvent)
		if err != nil {
			return false, err
		}
		oldPerm := fmt.Sprintf("可读全部文件/目录:%v", updateReadPermEvent.OldPerm.AllowAll)
		if !updateReadPermEvent.OldPerm.AllowAll && len(updateReadPermEvent.OldPerm.PathList) > 0 {
			oldPerm = oldPerm + fmt.Sprintf(",可读文件/目录:%s", strings.Join(updateReadPermEvent.OldPerm.PathList, ","))
		}
		newPerm := fmt.Sprintf("可读全部文件/目录:%v", updateReadPermEvent.NewPerm.AllowAll)
		if !updateReadPermEvent.NewPerm.AllowAll && len(updateReadPermEvent.NewPerm.PathList) > 0 {
			newPerm = newPerm + fmt.Sprintf(",可读文件/目录:%s", strings.Join(updateReadPermEvent.NewPerm.PathList, ","))
		}

		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 文件/目录读权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateReadPermEvent.ScriptSuiteName, oldPerm, newPerm)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateWritePermEvent := &events_script.UpdateWritePermEvent{}
	if event.EventData.MessageIs(updateWritePermEvent) {
		err = event.EventData.UnmarshalTo(updateWritePermEvent)
		if err != nil {
			return false, err
		}
		oldPerm := fmt.Sprintf("可写全部文件/目录:%v", updateWritePermEvent.OldPerm.AllowAll)
		if !updateWritePermEvent.OldPerm.AllowAll && len(updateWritePermEvent.OldPerm.PathList) > 0 {
			oldPerm = oldPerm + fmt.Sprintf(",可写文件/目录:%s", strings.Join(updateWritePermEvent.OldPerm.PathList, ","))
		}
		newPerm := fmt.Sprintf("可写全部文件/目录:%v", updateWritePermEvent.NewPerm.AllowAll)
		if !updateWritePermEvent.NewPerm.AllowAll && len(updateWritePermEvent.NewPerm.PathList) > 0 {
			newPerm = newPerm + fmt.Sprintf(",可写文件/目录:%s", strings.Join(updateWritePermEvent.NewPerm.PathList, ","))
		}

		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 文件/目录写权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateWritePermEvent.ScriptSuiteName, oldPerm, newPerm)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateRunPermEvent := &events_script.UpdateRunPermEvent{}
	if event.EventData.MessageIs(updateRunPermEvent) {
		err = event.EventData.UnmarshalTo(updateRunPermEvent)
		if err != nil {
			return false, err
		}
		oldPerm := fmt.Sprintf("运行所有外部程序:%v", updateRunPermEvent.OldPerm.AllowAll)
		if !updateRunPermEvent.OldPerm.AllowAll && len(updateRunPermEvent.OldPerm.FileList) > 0 {
			oldPerm = oldPerm + fmt.Sprintf(",可运行外部程序:%s", strings.Join(updateRunPermEvent.OldPerm.FileList, ","))
		}
		newPerm := fmt.Sprintf("运行所有外部程序:%v", updateRunPermEvent.NewPerm.AllowAll)
		if !updateRunPermEvent.NewPerm.AllowAll && len(updateRunPermEvent.NewPerm.FileList) > 0 {
			newPerm = newPerm + fmt.Sprintf(",可运行外部程序:%s", strings.Join(updateRunPermEvent.NewPerm.FileList, ","))
		}

		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 外部程序运行权限。旧权限 %s。新权限 %s。", event.UserDisplayName, event.ProjectName,
			updateRunPermEvent.ScriptSuiteName, oldPerm, newPerm)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateScriptEvent := &events_script.UpdateScriptEvent{}
	if event.EventData.MessageIs(updateScriptEvent) {
		err = event.EventData.UnmarshalTo(updateScriptEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 脚本内容。", event.UserDisplayName, event.ProjectName,
			updateScriptEvent.ScriptSuiteName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateExecUserEvent := &events_script.UpdateExecUserEvent{}
	if event.EventData.MessageIs(updateExecUserEvent) {
		err = event.EventData.UnmarshalTo(updateExecUserEvent)
		if err != nil {
			return false, err
		}
		oldExecUser := "root"
		if updateExecUserEvent.OldExecUser != "" {
			oldExecUser = updateExecUserEvent.OldExecUser
		}
		newExecUser := "root"
		if updateExecUserEvent.NewExecUser != "" {
			newExecUser = updateExecUserEvent.NewExecUser
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 执行用户。旧执行用户 %s,新执行用户 %s", event.UserDisplayName, event.ProjectName,
			updateExecUserEvent.ScriptSuiteName, oldExecUser, newExecUser)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEnvParamDefEvent := &events_script.UpdateEnvParamDefEvent{}
	if event.EventData.MessageIs(updateEnvParamDefEvent) {
		err = event.EventData.UnmarshalTo(updateEnvParamDefEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 环境参数定义。旧环境参数定义 %s。新环境参数定义 %s。", event.UserDisplayName, event.ProjectName,
			updateEnvParamDefEvent.ScriptSuiteName, genEnvParamDefStr(updateEnvParamDefEvent.OldEnvParamDefList), genEnvParamDefStr(updateEnvParamDefEvent.NewEnvParamDefList))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateArgParamDefEvent := &events_script.UpdateArgParamDefEvent{}
	if event.EventData.MessageIs(updateArgParamDefEvent) {
		err = event.EventData.UnmarshalTo(updateArgParamDefEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新脚本套件 %s 命令行参数定义。", event.UserDisplayName, event.ProjectName,
			updateArgParamDefEvent.ScriptSuiteName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	recoverScriptEvent := &events_script.RecoverScriptEvent{}
	if event.EventData.MessageIs(recoverScriptEvent) {
		err = event.EventData.UnmarshalTo(recoverScriptEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 恢复脚本套件 %s 脚本内容到历史版本(%s)。", event.UserDisplayName, event.ProjectName,
			recoverScriptEvent.ScriptSuiteName, time.Unix(recoverScriptEvent.ScriptTime/1000, 0).Format("2006-01-02 15:04:05"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	execEvent := &events_script.ExecEvent{}
	if event.EventData.MessageIs(execEvent) {
		err = event.EventData.UnmarshalTo(execEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 执行脚本套件 %s。环境参数 %s。命令行参数 %s。", event.UserDisplayName, event.ProjectName,
			execEvent.ScriptSuiteName, genEnvParamStr(execEvent.EnvParamList), strings.Join(execEvent.ArgParamList, " "))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
