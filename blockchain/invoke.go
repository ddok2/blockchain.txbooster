package blockchain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	_ "log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/common/errors/status"
)

func CCTxArgs(args []string) [][]byte {
	var arr = [][]byte{}
	for i := 0; i < len(args); i++ {
		arr = append(arr, []byte(args[i]))
	}

	return arr
}

func GetGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	n, _ := strconv.ParseUint(string(b), 10, 64)
	return n
}

func (setup *FabricSetup) Invoke(fcn string, args []string) ([]map[string]string, error) {
	logger.Info("Invoke function start...")
	logger.Info("Invoke goroutine id: ", GetGID())

	eventID := args[1]

	reg, notifier, err := setup.event.RegisterChaincodeEvent(setup.ChainCodeID, eventID)
	if err != nil {
		logger.Info("eventID: ", eventID, "Error: ", err.Error())
		return nil, err
	}
	defer setup.event.Unregister(reg)

	response, err := setup.client.Execute(channel.Request{ChaincodeID: setup.ChainCodeID,
		Fcn: fcn, Args: CCTxArgs(args)})

	c := make(map[string][]map[string]string)

	if err != nil {
		if strings.Contains(err.Error(), "MVCC_READ_CONFLICT") {
			_ = json.Unmarshal(response.Payload, &c)
			results, _ := c["results"]
			for _, result := range results {
				result["code"] = "11"
			}

			return results, err
		}
		return nil, err
	}

	_ = json.Unmarshal(response.Payload, &c)

	results, ok := c["results"]
	if !ok {
		return nil, fmt.Errorf("result error")
	}

	select {
	case ccEvent := <-notifier:
		_ = ccEvent
	case <-time.After(time.Second * 20):
		return nil, fmt.Errorf("did NOT receive CC event for eventId(%s)", eventID)
	}

	return results, nil
}

func (setup *FabricSetup) SingleInvoke(fcn string, args []string) (string, error) {
	logger.Info("Invoke function start...")
	logger.Info("Invoke goroutine id: ", GetGID())

	response, err := setup.client.Execute(
		channel.Request{
			ChaincodeID: setup.ChainCodeID,
			Fcn:         fcn, Args: CCTxArgs(args),
		},
	)
	if err != nil {
		errStatus, isFabricErr := status.FromError(err)
		if !isFabricErr {
			return "", err
		}
		return "", errors.New(errStatus.Message)
	}

	return string(response.Payload), nil
}
