package widget_store_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/widget_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/widget_store_api"
)

type WidgetStoreApiImpl struct {
	widget_store_api.UnimplementedWidgetStoreApiServer
}

func (apiImpl *WidgetStoreApiImpl) ListWidget(ctx context.Context, req *widget_store_api.ListWidgetRequest) (*widget_store_api.ListWidgetResponse, error) {
	widgetItemList, err := widget_dao.WidgetDao.List(ctx)
	if err != nil {
		return nil, err
	}
	widgetList := []*widget_store_api.WidgetInfo{}
	for _, widgetItem := range widgetItemList {
		widgetList = append(widgetList, widgetItem.ToWidgetInfo())
	}
	return &widget_store_api.ListWidgetResponse{
		Code:       widget_store_api.ListWidgetResponse_CODE_OK,
		WidgetList: widgetList,
	}, nil
}
