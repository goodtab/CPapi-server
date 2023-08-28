package rss_api_serv

import "jihulab.com/linksaas/proto-gen-go/rss_api"

type RssApiImpl struct {
	rss_api.UnimplementedRssApiServer
	remoteAddr string
}

func NewRssApiImpl(remoteAddr string) *RssApiImpl {
	return &RssApiImpl{remoteAddr: remoteAddr}
}
