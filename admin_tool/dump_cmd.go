package main

import (
	"encoding/json"

	"atomgit.com/openlinksaas/api-server/dao/appstore_dao"
	"atomgit.com/openlinksaas/api-server/dao/docker_dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/api-server/dao/sw_dao"
	"github.com/spf13/cobra"
)

var dumpDataPath string

var DumpCmd = &cobra.Command{
	Use: "dump",
}

var dumpMinAppCmd = &cobra.Command{
	Use: "minApp",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := InitConfig()
		if err != nil {
			return err
		}
		cateItemList, err := appstore_dao.CateDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		cateListData, err := json.MarshalIndent(cateItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "minApp"}, "cateList.json", cateListData)
		if err != nil {
			return err
		}
		appItemList, err := appstore_dao.AppDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		appListData, err := json.MarshalIndent(appItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "minApp"}, "appList.json", appListData)
		if err != nil {
			return err
		}
		for _, appItem := range appItemList {
			//下载图片
			if appItem.BaseInfo.IconFileId != "" {
				data, err := getFileData(cmd.Context(), "globalAppStore", appItem.BaseInfo.IconFileId)
				if err != nil {
					return err
				}
				err = saveFile([]string{dumpDataPath, "minApp", "icons"}, appItem.BaseInfo.IconFileId+".png", data)
				if err != nil {
					return err
				}
			}
			//下载应用
			if appItem.FileId != "" {
				data, err := getFileData(cmd.Context(), "globalAppStore", appItem.FileId)
				if err != nil {
					return err
				}
				err = saveFile([]string{dumpDataPath, "minApp", "apps"}, appItem.FileId+".zip", data)
				if err != nil {
					return err
				}
			}
		}
		return nil
	},
}

var dumpSoftWareCmd = &cobra.Command{
	Use: "softWare",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := InitConfig()
		if err != nil {
			return err
		}
		cateItemList, err := sw_dao.CateDao.List(cmd.Context())
		if err != nil {
			return err
		}
		cateListData, err := json.MarshalIndent(cateItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "softWare"}, "cateList.json", cateListData)
		if err != nil {
			return err
		}
		swItemList, err := sw_dao.SoftwareDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		swListData, err := json.MarshalIndent(swItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "softWare"}, "softWareList.json", swListData)
		if err != nil {
			return err
		}
		for _, swItem := range swItemList {
			//下载图片
			if swItem.IconFileId != "" {
				data, err := getFileData(cmd.Context(), "globalSwStore", swItem.IconFileId)
				if err != nil {
					return err
				}
				err = saveFile([]string{dumpDataPath, "softWare", "icons"}, swItem.IconFileId+".png", data)
				if err != nil {
					return err
				}
			}
		}
		return nil
	},
}

var dumpIdeaStoreCmd = &cobra.Command{
	Use: "ideaStore",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := InitConfig()
		if err != nil {
			return err
		}
		cateItemList, err := idea_dao.IdeaStoreCateDao.List(cmd.Context())
		if err != nil {
			return err
		}
		cateListData, err := json.MarshalIndent(cateItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "ideaStore"}, "cateList.json", cateListData)
		if err != nil {
			return err
		}
		storeItemList, err := idea_dao.IdeaStoreDao.List(cmd.Context(), false, "")
		if err != nil {
			return err
		}
		storeListData, err := json.MarshalIndent(storeItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "ideaStore"}, "storeList.json", storeListData)
		if err != nil {
			return err
		}
		for _, storeItem := range storeItemList {
			ideaItemList, err := idea_dao.StoreIdeaDao.ListByStore(cmd.Context(), storeItem.IdeaStoreId)
			if err != nil {
				return err
			}
			ideaListData, err := json.MarshalIndent(ideaItemList, "", "  ")
			if err != nil {
				return err
			}
			err = saveFile([]string{dumpDataPath, "ideaStore", "ideas"}, storeItem.IdeaStoreId+".json", ideaListData)
			if err != nil {
				return err
			}
		}
		return nil
	},
}

var dumpDockerTplCmd = &cobra.Command{
	Use: "dockerTpl",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := InitConfig()
		if err != nil {
			return err
		}
		cateItemList, err := docker_dao.CateDao.List(cmd.Context())
		if err != nil {
			return err
		}
		cateListData, err := json.MarshalIndent(cateItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "dockerTpl"}, "cateList.json", cateListData)
		if err != nil {
			return err
		}
		appItemList, err := docker_dao.AppDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		appListData, err := json.MarshalIndent(appItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "dockerTpl"}, "appList.json", appListData)
		if err != nil {
			return err
		}
		imageItemList, err := docker_dao.AppImageDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		imageListData, err := json.MarshalIndent(imageItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "dockerTpl"}, "imageList.json", imageListData)
		if err != nil {
			return err
		}
		tplItemList, err := docker_dao.TemplateDao.ListAll(cmd.Context())
		if err != nil {
			return err
		}
		tplListData, err := json.MarshalIndent(tplItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "dockerTpl"}, "tplList.json", tplListData)
		if err != nil {
			return err
		}
		for _, appItem := range appItemList {
			if appItem.IconFileId == "" {
				continue
			}
			data, err := getFileData(cmd.Context(), "globalDockerTemplate", appItem.IconFileId)
			if err != nil {
				return err
			}
			err = saveFile([]string{dumpDataPath, "dockerTpl", "icons"}, appItem.IconFileId+".png", data)
			if err != nil {
				return err
			}
		}
		for _, imageItem := range imageItemList {
			if imageItem.RawFileId != "" {
				data, err := getFileData(cmd.Context(), "globalDockerTemplate", imageItem.RawFileId)
				if err != nil {
					return err
				}
				err = saveFile([]string{dumpDataPath, "dockerTpl", "images"}, imageItem.RawFileId+".png", data)
				if err != nil {
					return err
				}
			}
			if imageItem.ThumbFileId != "" {
				data, err := getFileData(cmd.Context(), "globalDockerTemplate", imageItem.ThumbFileId)
				if err != nil {
					return err
				}
				err = saveFile([]string{dumpDataPath, "dockerTpl", "images"}, imageItem.ThumbFileId+".png", data)
				if err != nil {
					return err
				}
			}
		}
		for _, tplItem := range tplItemList {
			if tplItem.FileId == "" {
				continue
			}
			data, err := getFileData(cmd.Context(), "globalDockerTemplate", tplItem.FileId)
			if err != nil {
				return err
			}
			err = saveFile([]string{dumpDataPath, "dockerTpl", "tpls"}, tplItem.FileId+".zip", data)
			if err != nil {
				return err
			}
		}
		return nil
	},
}

type SkillCatePkgInfo struct {
	ResourceList []*skill_center_dao.ResourceInfoDbItem    `json:"resourceList"`
	FolderList   []*skill_center_dao.SkillFolderInfoDbItem `json:"folderList"`
	PointList    []*skill_center_dao.SkillPointInfoDbItem  `json:"pointList"`
}

var dumpSkillCenterCmd = &cobra.Command{
	Use: "skillCenter",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := InitConfig()
		if err != nil {
			return err
		}
		cateItemList, err := skill_center_dao.CateDao.List(cmd.Context(), false, false)
		if err != nil {
			return err
		}
		cateListData, err := json.MarshalIndent(cateItemList, "", "  ")
		if err != nil {
			return err
		}
		err = saveFile([]string{dumpDataPath, "skillCenter"}, "cateList.json", cateListData)
		if err != nil {
			return err
		}

		for _, cateItem := range cateItemList {
			resourceItemList, err := skill_center_dao.ResourceDao.List(cmd.Context(), cateItem.CateId)
			if err != nil {
				return err
			}
			folderItemList, err := skill_center_dao.FolderDao.List(cmd.Context(), cateItem.CateId, false, "")
			if err != nil {
				return err
			}
			pointItemList, err := skill_center_dao.PointDao.List(cmd.Context(), cateItem.CateId, false, "")
			if err != nil {
				return err
			}
			pkgInfo := &SkillCatePkgInfo{
				ResourceList: resourceItemList,
				FolderList:   folderItemList,
				PointList:    pointItemList,
			}
			pkgInfoData, err := json.MarshalIndent(pkgInfo, "", "  ")
			if err != nil {
				return err
			}
			err = saveFile([]string{dumpDataPath, "skillCenter", "pkgs"}, cateItem.CateId+".json", pkgInfoData)
			if err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	DumpCmd.PersistentFlags().StringVar(&dumpDataPath, "dataPath", "", "dump target path")
	DumpCmd.MarkPersistentFlagRequired("dataPath")
	DumpCmd.AddCommand(dumpMinAppCmd, dumpSoftWareCmd, dumpIdeaStoreCmd, dumpDockerTplCmd, dumpSkillCenterCmd)
}
