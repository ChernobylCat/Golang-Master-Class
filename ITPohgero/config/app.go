package config

import "github.com/gin-gonic/gin"

const ENV = "local"
const FilePath = "storage"

func Timezone() string {
	return "Asia/Jakarta"
}

func FileMaxUpload(r *gin.Engine) {
	r.MaxMultipartMemory = 8 << 20 // 8 MiB
}
