package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	h "github.com/alfianX/jserver/helper"
	"github.com/alfianX/jserver/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func (s *Service) Status(ctx context.Context, req *structpb.Struct) (*structpb.Struct, error) {
	response := types.ResponseDynamicStatus{}

	md, _ := metadata.FromIncomingContext(ctx)

	data := req.AsMap()

	hostQRA := md.Get("host-qr")
	hostCodeA := md.Get("Host-Code")
	var host string
	var hostCode string

	if hostQRA != nil {
		host = hostQRA[0]
	} else {
		return nil, status.Errorf(codes.InvalidArgument, "missing header Host-Qr!")
	}

	if hostCodeA != nil {
		hostCode = hostCodeA[0]
	} else {
		return nil, status.Errorf(codes.InvalidArgument, "missing header Host-Code!")
	}

	// cookie, err := h.AuthenticateOdoo(s.config.CnfGlob.OdooURL + "/web/session/authenticate")
	// if err != nil {
	// 	h.ErrorLog("QR-Dynamic - Get cookie odoo : " + err.Error())
	// 	return nil, status.Errorf(codes.Internal, "Service malfunction, code : O3")
	// }

	// if cookie == "" {
	// 	h.ErrorLog("QR-Dynamic - Cookie odoo empty !")
	// 	return nil, status.Errorf(codes.Internal, "Service malfunction, code : O4")
	// }

	res, err := h.CheckCodeTrxJournal(hostCode, s.config.CnfGlob.OdooURL+"/iid_api_manage")
	if err != nil {
		h.ErrorLog("QR-Dynamic - Check code trx journal : "+err.Error(), "qr_dynamic")
		return nil, status.Errorf(codes.Internal, "Service malfunction, code : O2")
	}

	if res != "ok" {
		return nil, status.Errorf(codes.InvalidArgument, "Host-Code not registered!")
	}

	reqData, _ := json.Marshal(data)
	requestData := string(reqData)
	requestData = strings.ReplaceAll(requestData, "\n", "")
	requestData = strings.ReplaceAll(requestData, " ", "")

	id, err := s.jackdbService.QrCallbackSave(ctx, host, requestData)
	if err != nil {
		h.ErrorLog("QR-Dynamic - Save data : "+err.Error(), "qr_dynamic")
		return nil, status.Errorf(codes.Internal, "Service malfunction, code : S0")
	}

	response.Status = "SUCCESS"
	response.Message = "Callback success"
	response.Data = data

	respB, _ := json.Marshal(response)
	responseData := string(respB)
	responseData = strings.ReplaceAll(responseData, "\n", "")
	responseData = strings.ReplaceAll(responseData, " ", "")

	err = s.jackdbService.QrCallbackUpdateResponse(ctx, responseData, id)
	if err != nil {
		h.ErrorLog("QR-Dynamic - Update data : "+err.Error(), "qr_dynamic")
		return nil, status.Errorf(codes.Internal, "Service malfunction, code : U0")
	}

	// ====================================================================
	// LOGIC RETRY SEND TO ODOO (ASYNCHRONOUS BACKGROUND TASK)
	// ====================================================================
	go func() {
		for {
			// Memanggil SendToOdoo
			errOdoo := h.SendToOdoo(s.config.CnfGlob.OdooURL+"/iid_api_manage", host, "Transaction", hostCode, host, requestData)

			// Jika errOdoo nil (sukses), keluar dari loop background
			if errOdoo == nil {
				// Anda bisa menambahkan log sukses di sini jika mau
				fmt.Println("Success send to Odoo")
				return
			}

			fmt.Println("Send odoo failed, retrying in 1 minute")
			// Jika gagal, catat error ke log
			h.ErrorLog(fmt.Sprintf("QR-Dynamic - Send to odoo failed, retrying in 1 minute. Request: %v, Error: %v", requestData, errOdoo), "qr_dynamic")

			// Tunggu 1 menit sebelum mengulang loop
			time.Sleep(1 * time.Minute)
		}
	}()
	// ====================================================================

	return h.RespondGrpc(response), nil
}
