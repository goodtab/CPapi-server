package admin_auth_api_serv

import (
	"fmt"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestPubKey(t *testing.T) {
	pubKeyStr := `ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQDPBWODPCe+Sx8LIifM8Gwj1PnYQvQA4BDWvhyyGpPJecaIwSMPt7svb5eMp5M9kbaOGtQ+nrtGhR65k/Q/x0GScrOuAq5f65cIDLzK4V1xttKDbd4ptIPTgyE7mzZUF19P+qhpSYwClCWs+Nonk/z/DOrImH3FQFfY3WRorOB5CORMBfv1YovChe/zmop9yhXolej9OBdLBUv4qQD4/l6i46nN7pBMsa6GgsqBCMmECDNoyv8+MKaodGiDL3uGzW5is4meTYiBXmopJ5V0uMkvcLeGHrPzdI/s0m41RcASqpsxIsH/5cge1+egH30/q3iJdHxa1s/jXLklWIWATb9QWMugFOG2zlZ67FkGp1UWWPlggM3XzFQmGbwC020UvpsItaNQcYRR56OWu98mJaUTQ6thCVyPZcGCJweXD2PTPVyeZcClRHSeQcTrWvSBkh2TsPyPTkDOvUPLf25lILHPMuw+NuvFTHgtPpKqdvBtWYyKOaHKFC4xq4BzeLNdqG8= xx@zz`
	pubKey, comment, opts, _, err := ssh.ParseAuthorizedKey([]byte(pubKeyStr))
	if err != nil {
		fmt.Println(err)
		t.FailNow()
	}
	fmt.Println(pubKey, comment, opts)
	//TODO
}
