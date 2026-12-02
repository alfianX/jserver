package handler

import (
	"sync"

	"github.com/alfianX/jserver/database/jackdb_param/repo"
	servicedb "github.com/alfianX/jserver/database/jackdb_param/service_db"
	"github.com/gin-gonic/gin"
	"github.com/jhump/protoreflect/grpcreflect"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type service struct {
	mu                 sync.Mutex
	logger             *logrus.Logger
	router             *gin.Engine
	jackdbParamService servicedb.Service

	grpcConns      map[string]*grpc.ClientConn
	reflectClients map[string]*grpcreflect.Client
}

func NewHandler(lg *logrus.Logger, rtr *gin.Engine, db *gorm.DB) *service {
	return &service{
		logger:             lg,
		router:             rtr,
		jackdbParamService: servicedb.NewService(repo.NewRepo(db)),

		grpcConns:      make(map[string]*grpc.ClientConn),
		reflectClients: make(map[string]*grpcreflect.Client),
	}
}

func (s *service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for addr, conn := range s.grpcConns {
		if err := conn.Close(); err != nil {
			s.logger.Errorf("Gagal menutup koneksi gRPC ke %s: %v", addr, err)
		} else {
			s.logger.Infof("Koneksi gRPC ke %s berhasil ditutup", addr)
		}
	}
}
